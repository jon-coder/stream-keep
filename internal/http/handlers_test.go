package httpx

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"video-streaming-go/internal/videos"
)

func TestUploadMissingFile(t *testing.T) {
	t.Parallel()

	h := newTestHandlers()
	req := httptest.NewRequest(http.MethodPost, "/videos/upload", http.NoBody)
	rec := httptest.NewRecorder()

	h.Upload(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestUploadSuccessRedirectsToLibrary(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{}
	store := &fakeStore{}
	h := newTestHandlers()
	h.Repo = repo
	h.Store = store

	req := newMultipartUploadRequest(t, "movie.mp4", "video/mp4", []byte("video-bytes"))
	rec := httptest.NewRecorder()

	h.Upload(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusSeeOther)
	}
	if location := rec.Header().Get("Location"); location != "/videos" {
		t.Fatalf("location = %q, want %q", location, "/videos")
	}
	if repo.inserted.ID == "" {
		t.Fatalf("expected repo insert to be called")
	}
	if store.putBucket != "videos" || store.putObjectKey == "" {
		t.Fatalf("expected store put to be called, got bucket=%q key=%q", store.putBucket, store.putObjectKey)
	}
}

func TestLibraryPageRendersVideos(t *testing.T) {
	t.Parallel()

	h := newTestHandlers()
	h.Repo = &fakeRepo{
		listItems: []videos.Video{
			{
				ID:          "video-1",
				Original:    "demo.mp4",
				ContentType: "video/mp4",
				SizeBytes:   1024,
				CreatedAt:   time.Date(2026, time.April, 21, 12, 0, 0, 0, time.UTC),
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/videos", nil)
	rec := httptest.NewRecorder()

	h.LibraryPage(rec, req)

	body := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	for _, want := range []string{"demo.mp4", "/player/video-1", "action=\"/videos/upload\"", "Remove"} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %q", want)
		}
	}
}

func TestLibraryPageEmptyState(t *testing.T) {
	t.Parallel()

	h := newTestHandlers()
	h.Repo = &fakeRepo{}

	req := httptest.NewRequest(http.MethodGet, "/videos", nil)
	rec := httptest.NewRecorder()

	h.LibraryPage(rec, req)

	if !strings.Contains(rec.Body.String(), "No videos uploaded yet") {
		t.Fatalf("expected empty state message in response body")
	}
}

func TestPlayerPageRendersStreamSource(t *testing.T) {
	t.Parallel()

	h := newTestHandlers()
	h.Repo = &fakeRepo{
		getItem: videos.Video{
			ID:          "video-1",
			Original:    "demo.mp4",
			ContentType: "video/mp4",
			CreatedAt:   time.Date(2026, time.April, 21, 12, 0, 0, 0, time.UTC),
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/player/video-1", nil)
	rec := httptest.NewRecorder()

	h.PlayerPage(rec, req, "video-1")

	body := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	for _, want := range []string{"/player/stream/video-1", "demo.mp4", "Back to library"} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %q", want)
		}
	}
}

func TestDeleteVideoSuccess(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{
		getItem: videos.Video{ID: "video-1", Bucket: "videos", ObjectKey: "object-1"},
	}
	store := &fakeStore{}
	h := newTestHandlers()
	h.Repo = repo
	h.Store = store

	req := httptest.NewRequest(http.MethodPost, "/videos/video-1/delete", nil)
	rec := httptest.NewRecorder()

	h.DeleteVideo(rec, req, "video-1")

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusSeeOther)
	}
	if store.deletedKey != "object-1" {
		t.Fatalf("deleted key = %q, want %q", store.deletedKey, "object-1")
	}
	if repo.deletedID != "video-1" {
		t.Fatalf("deleted id = %q, want %q", repo.deletedID, "video-1")
	}
}

func TestDeleteVideoNotFound(t *testing.T) {
	t.Parallel()

	h := newTestHandlers()
	h.Repo = &fakeRepo{getErr: sql.ErrNoRows}
	h.Store = &fakeStore{}

	req := httptest.NewRequest(http.MethodPost, "/videos/missing/delete", nil)
	rec := httptest.NewRecorder()

	h.DeleteVideo(rec, req, "missing")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestDeleteVideoStorageFailureStopsMetadataDelete(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{
		getItem: videos.Video{ID: "video-1", Bucket: "videos", ObjectKey: "object-1"},
	}
	h := newTestHandlers()
	h.Repo = repo
	h.Store = &fakeStore{deleteErr: errors.New("boom")}

	req := httptest.NewRequest(http.MethodPost, "/videos/video-1/delete", nil)
	rec := httptest.NewRecorder()

	h.DeleteVideo(rec, req, "video-1")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if repo.deletedID != "" {
		t.Fatalf("repo delete should not be called when storage delete fails")
	}
}

func TestDeleteVideoDatabaseFailure(t *testing.T) {
	t.Parallel()

	repo := &fakeRepo{
		getItem:   videos.Video{ID: "video-1", Bucket: "videos", ObjectKey: "object-1"},
		deleteErr: errors.New("db failure"),
	}
	store := &fakeStore{}
	h := newTestHandlers()
	h.Repo = repo
	h.Store = store

	req := httptest.NewRequest(http.MethodPost, "/videos/video-1/delete", nil)
	rec := httptest.NewRecorder()

	h.DeleteVideo(rec, req, "video-1")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if store.deletedKey != "object-1" {
		t.Fatalf("storage delete should run before repo delete")
	}
}

func TestStreamFullContent(t *testing.T) {
	t.Parallel()

	h := newTestHandlers()
	h.Repo = &fakeRepo{
		getItem: videos.Video{
			ID:          "video-1",
			Bucket:      "videos",
			ObjectKey:   "object-1",
			SizeBytes:   5,
			ContentType: "video/mp4",
		},
	}
	h.Store = &fakeStore{rangeData: []byte("hello")}

	req := httptest.NewRequest(http.MethodGet, "/player/stream/video-1", nil)
	rec := httptest.NewRecorder()

	h.Stream(rec, req, "video-1")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.String() != "hello" {
		t.Fatalf("body = %q, want %q", rec.Body.String(), "hello")
	}
}

func TestStreamPartialContent(t *testing.T) {
	t.Parallel()

	h := newTestHandlers()
	h.Repo = &fakeRepo{
		getItem: videos.Video{
			ID:          "video-1",
			Bucket:      "videos",
			ObjectKey:   "object-1",
			SizeBytes:   5,
			ContentType: "video/mp4",
		},
	}
	h.Store = &fakeStore{rangeData: []byte("hello")}

	req := httptest.NewRequest(http.MethodGet, "/player/stream/video-1", nil)
	req.Header.Set("Range", "bytes=1-3")
	rec := httptest.NewRecorder()

	h.Stream(rec, req, "video-1")

	if rec.Code != http.StatusPartialContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusPartialContent)
	}
	if rec.Body.String() != "ell" {
		t.Fatalf("body = %q, want %q", rec.Body.String(), "ell")
	}
	if got := rec.Header().Get("Content-Range"); got != "bytes 1-3/5" {
		t.Fatalf("Content-Range = %q, want %q", got, "bytes 1-3/5")
	}
}

func TestStreamRejectsInvalidRange(t *testing.T) {
	t.Parallel()

	h := newTestHandlers()
	h.Repo = &fakeRepo{
		getItem: videos.Video{
			ID:          "video-1",
			Bucket:      "videos",
			ObjectKey:   "object-1",
			SizeBytes:   5,
			ContentType: "video/mp4",
		},
	}
	h.Store = &fakeStore{rangeData: []byte("hello")}

	req := httptest.NewRequest(http.MethodGet, "/player/stream/video-1", nil)
	req.Header.Set("Range", "bytes=-2")
	rec := httptest.NewRecorder()

	h.Stream(rec, req, "video-1")

	if rec.Code != http.StatusRequestedRangeNotSatisfiable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusRequestedRangeNotSatisfiable)
	}
}

func newMultipartUploadRequest(t *testing.T, filename, contentType string, body []byte) *http.Request {
	t.Helper()

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("CreateFormFile() error = %v", err)
	}
	if _, err := part.Write(body); err != nil {
		t.Fatalf("part.Write() error = %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("writer.Close() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/videos/upload", &buf)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Accept", "text/html")
	_ = contentType

	return req
}

func newTestHandlers() *Handlers {
	return &Handlers{
		Repo:   &fakeRepo{},
		Store:  &fakeStore{},
		Bucket: "videos",
		Now: func() time.Time {
			return time.Date(2026, time.April, 21, 12, 0, 0, 0, time.UTC)
		},
	}
}

type fakeRepo struct {
	inserted  videos.Video
	getItem   videos.Video
	getErr    error
	listItems []videos.Video
	listErr   error
	deleteErr error
	deletedID string
}

func (f *fakeRepo) Insert(_ context.Context, v videos.Video) error {
	f.inserted = v
	return nil
}

func (f *fakeRepo) Get(_ context.Context, id string) (videos.Video, error) {
	if f.getErr != nil {
		return videos.Video{}, f.getErr
	}
	if f.getItem.ID == "" {
		return videos.Video{}, sql.ErrNoRows
	}
	return f.getItem, nil
}

func (f *fakeRepo) List(context.Context) ([]videos.Video, error) {
	return f.listItems, f.listErr
}

func (f *fakeRepo) Delete(_ context.Context, id string) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	f.deletedID = id
	return nil
}

type fakeStore struct {
	putBucket    string
	putObjectKey string
	rangeData    []byte
	deleteErr    error
	deletedKey   string
}

func (f *fakeStore) Put(_ context.Context, bucket, objectKey string, r io.Reader, _ int64, _ string) error {
	f.putBucket = bucket
	f.putObjectKey = objectKey
	_, _ = io.ReadAll(r)
	return nil
}

func (f *fakeStore) GetRange(_ context.Context, _, _ string, start, end int64) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(f.rangeData[start : end+1])), nil
}

func (f *fakeStore) Delete(_ context.Context, _ string, objectKey string) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	f.deletedKey = objectKey
	return nil
}
