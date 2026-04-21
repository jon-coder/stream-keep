package httpx

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"video-streaming-go/internal/videos"
)

type VideoRepository interface {
	Insert(ctx context.Context, v videos.Video) error
	Get(ctx context.Context, id string) (videos.Video, error)
	List(ctx context.Context) ([]videos.Video, error)
	Delete(ctx context.Context, id string) error
}

type ObjectStore interface {
	Put(ctx context.Context, bucket, objectKey string, r io.Reader, size int64, contentType string) error
	GetRange(ctx context.Context, bucket, objectKey string, start, end int64) (io.ReadCloser, error)
	Delete(ctx context.Context, bucket, objectKey string) error
}

type Handlers struct {
	Repo   VideoRepository
	Store  ObjectStore
	Bucket string
	Now    func() time.Time
}

func (h *Handlers) LibraryPage(w http.ResponseWriter, r *http.Request) {
	items, err := h.Repo.List(r.Context())
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	data := libraryPageData{
		Videos:    items,
		HasVideos: len(items) > 0,
	}

	renderHTML(w, libraryPageTemplate, data)
}

func (h *Handlers) UploadPage(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/videos", http.StatusSeeOther)
}

func (h *Handlers) Upload(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	r.Body = http.MaxBytesReader(w, r.Body, 1<<30)

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "missing file", http.StatusBadRequest)
		return
	}
	defer file.Close()
	uploadReader := io.Reader(file)

	id := uuid.NewString()
	orig := header.Filename
	safe := sanitizeFilename(orig)
	objectKey := id + "-" + safe

	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = mimeFromExt(orig)
		if contentType == "" {
			contentType = "application/octet-stream"
		}
	}

	size := header.Size
	if size <= 0 {
		body, err := io.ReadAll(file)
		if err != nil {
			http.Error(w, "unable to read file", http.StatusBadRequest)
			return
		}
		size = int64(len(body))
		uploadReader = bytes.NewReader(body)
	}

	if err := h.Store.Put(ctx, h.Bucket, objectKey, uploadReader, size, contentType); err != nil {
		http.Error(w, "upload failed", http.StatusInternalServerError)
		return
	}

	video := videos.Video{
		ID:          id,
		Bucket:      h.Bucket,
		ObjectKey:   objectKey,
		SizeBytes:   size,
		ContentType: contentType,
		Original:    orig,
		CreatedAt:   h.now().UTC(),
	}
	if err := h.Repo.Insert(ctx, video); err != nil {
		http.Error(w, "db insert failed", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/videos", http.StatusSeeOther)
}

func (h *Handlers) DeleteVideo(w http.ResponseWriter, r *http.Request, id string) {
	video, err := h.Repo.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	if err := h.Store.Delete(r.Context(), video.Bucket, video.ObjectKey); err != nil {
		http.Error(w, "storage delete failed", http.StatusInternalServerError)
		return
	}

	if err := h.Repo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "db delete failed", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/videos", http.StatusSeeOther)
}

func (h *Handlers) Stream(w http.ResponseWriter, r *http.Request, id string) {
	ctx := r.Context()

	v, err := h.Repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	br, err := ParseSingleRange(r.Header.Get("Range"), v.SizeBytes)
	if err != nil {
		w.Header().Set("Content-Range", "bytes */"+itoa(v.SizeBytes))
		http.Error(w, "range not satisfiable", http.StatusRequestedRangeNotSatisfiable)
		return
	}

	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Content-Type", v.ContentType)

	chunkLen := br.End - br.Start + 1
	w.Header().Set("Content-Length", itoa(chunkLen))

	if br.Partial {
		w.Header().Set("Content-Range", "bytes "+itoa(br.Start)+"-"+itoa(br.End)+"/"+itoa(v.SizeBytes))
		w.WriteHeader(http.StatusPartialContent)
	} else {
		w.WriteHeader(http.StatusOK)
	}

	reader, err := h.Store.GetRange(ctx, v.Bucket, v.ObjectKey, br.Start, br.End)
	if err != nil {
		http.Error(w, "storage error", http.StatusInternalServerError)
		return
	}
	defer reader.Close()

	_, _ = io.CopyN(w, reader, chunkLen)
}

func (h *Handlers) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}

	return time.Now()
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func sanitizeFilename(name string) string {
	name = filepath.Base(name)
	name = strings.ReplaceAll(name, " ", "_")
	name = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			return r
		}
		return '_'
	}, name)
	return name
}

func mimeFromExt(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	if ext == "" {
		return ""
	}
	return mime.TypeByExtension(ext)
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	var b [32]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + (n % 10))
		n /= 10
	}
	return sign + string(b[i:])
}
