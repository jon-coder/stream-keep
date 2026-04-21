package app

import (
	"bytes"
	"context"
	"database/sql"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	httpx "video-streaming-go/internal/http"
	"video-streaming-go/internal/videos"
)

func TestNewRouterRegistersCoreRoutes(t *testing.T) {
	t.Parallel()

	router := NewRouter(&httpx.Handlers{
		Repo:   routerRepoStub{},
		Store:  routerStoreStub{},
		Bucket: "videos",
		Now: func() time.Time {
			return time.Date(2026, time.April, 21, 12, 0, 0, 0, time.UTC)
		},
	})

	tests := []struct {
		name       string
		method     string
		target     string
		wantStatus int
	}{
		{name: "health", method: http.MethodGet, target: "/health", wantStatus: http.StatusOK},
		{name: "library", method: http.MethodGet, target: "/videos", wantStatus: http.StatusOK},
		{name: "legacy upload page redirect", method: http.MethodGet, target: "/video/upload", wantStatus: http.StatusSeeOther},
		{name: "upload", method: http.MethodPost, target: "/videos/upload", wantStatus: http.StatusBadRequest},
		{name: "player", method: http.MethodGet, target: "/player/video-1", wantStatus: http.StatusOK},
		{name: "stream", method: http.MethodGet, target: "/player/stream/video-1", wantStatus: http.StatusOK},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(tt.method, tt.target, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("%s %s status = %d, want %d", tt.method, tt.target, rec.Code, tt.wantStatus)
			}
		})
	}
}

type routerRepoStub struct{}

func (routerRepoStub) Insert(context.Context, videos.Video) error { return nil }

func (routerRepoStub) Get(_ context.Context, id string) (videos.Video, error) {
	return videos.Video{
		ID:          id,
		Bucket:      "videos",
		ObjectKey:   "object-" + id,
		SizeBytes:   5,
		ContentType: "video/mp4",
		Original:    "demo.mp4",
		CreatedAt:   time.Date(2026, time.April, 21, 12, 0, 0, 0, time.UTC),
	}, nil
}

func (routerRepoStub) List(context.Context) ([]videos.Video, error) { return nil, nil }

func (routerRepoStub) Delete(context.Context, string) error { return nil }

type routerStoreStub struct{}

func (routerStoreStub) Put(context.Context, string, string, io.Reader, int64, string) error {
	return nil
}

func (routerStoreStub) GetRange(context.Context, string, string, int64, int64) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader([]byte("hello"))), nil
}

func (routerStoreStub) Delete(context.Context, string, string) error { return nil }

var _ = sql.ErrNoRows
