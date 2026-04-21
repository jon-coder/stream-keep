package app

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"video-streaming-go/internal/config"
	"video-streaming-go/internal/db"
	httpx "video-streaming-go/internal/http"
	"video-streaming-go/internal/storage"
	"video-streaming-go/internal/videos"
)

const migrationPath = "migrations/001_init.sql"

type Runtime struct {
	Server *http.Server
	DB     *sql.DB
}

func New(cfg config.Config) (*Runtime, error) {
	database, err := db.Open(cfg.SQLitePath)
	if err != nil {
		return nil, err
	}

	if err := db.Migrate(database, migrationPath); err != nil {
		return nil, err
	}

	store, err := storage.New(cfg.MinIOEndpoint, cfg.MinIOAccessKey, cfg.MinIOSecretKey, cfg.MinIOUseSSL)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := store.EnsureBucket(ctx, cfg.MinIOBucket); err != nil {
		return nil, err
	}

	repo := videos.NewRepo(database)
	handlers := &httpx.Handlers{Repo: repo, Store: store, Bucket: cfg.MinIOBucket}

	return &Runtime{
		Server: NewServer(cfg.Addr, NewRouter(handlers)),
		DB:     database,
	}, nil
}

func NewRouter(handlers *httpx.Handlers) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/videos", http.StatusSeeOther)
	})
	r.Get("/videos", handlers.LibraryPage)
	r.Get("/video/upload", handlers.UploadPage)
	r.Post("/video/upload", handlers.Upload)
	r.Post("/videos/upload", handlers.Upload)
	r.Post("/videos/{id}/delete", func(w http.ResponseWriter, r *http.Request) {
		handlers.DeleteVideo(w, r, chi.URLParam(r, "id"))
	})
	r.Get("/player/{id}", func(w http.ResponseWriter, r *http.Request) {
		handlers.PlayerPage(w, r, chi.URLParam(r, "id"))
	})
	r.Get("/player/stream/{id}", func(w http.ResponseWriter, r *http.Request) {
		handlers.Stream(w, r, chi.URLParam(r, "id"))
	})

	return r
}

func NewServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 0,
		IdleTimeout:  60 * time.Second,
	}
}
