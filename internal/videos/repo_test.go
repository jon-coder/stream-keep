package videos

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"video-streaming-go/internal/db"
)

func TestRepoCRUD(t *testing.T) {
	t.Parallel()

	repo := newTestRepo(t)
	ctx := context.Background()

	oldest := Video{
		ID:          "old",
		Bucket:      "videos",
		ObjectKey:   "old.mp4",
		SizeBytes:   10,
		ContentType: "video/mp4",
		Original:    "old.mp4",
		CreatedAt:   time.Date(2026, time.April, 20, 10, 0, 0, 0, time.UTC),
	}
	newest := Video{
		ID:          "new",
		Bucket:      "videos",
		ObjectKey:   "new.mp4",
		SizeBytes:   20,
		ContentType: "video/mp4",
		Original:    "new.mp4",
		CreatedAt:   time.Date(2026, time.April, 21, 10, 0, 0, 0, time.UTC),
	}

	for _, v := range []Video{oldest, newest} {
		if err := repo.Insert(ctx, v); err != nil {
			t.Fatalf("Insert(%s) error = %v", v.ID, err)
		}
	}

	got, err := repo.Get(ctx, newest.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID != newest.ID || got.ObjectKey != newest.ObjectKey {
		t.Fatalf("Get() = %#v, want video %q", got, newest.ID)
	}

	list, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("List() len = %d, want 2", len(list))
	}
	if list[0].ID != newest.ID || list[1].ID != oldest.ID {
		t.Fatalf("List() order = [%s %s], want [%s %s]", list[0].ID, list[1].ID, newest.ID, oldest.ID)
	}

	if err := repo.Delete(ctx, newest.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := repo.Get(ctx, newest.ID); err != sql.ErrNoRows {
		t.Fatalf("Get() after delete error = %v, want %v", err, sql.ErrNoRows)
	}
	if err := repo.Delete(ctx, "missing"); err != sql.ErrNoRows {
		t.Fatalf("Delete(missing) error = %v, want %v", err, sql.ErrNoRows)
	}
}

func newTestRepo(t *testing.T) *Repo {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "test.db")
	database, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("db.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })

	if err := db.Migrate(database, filepath.Join("..", "..", "migrations", "001_init.sql")); err != nil {
		t.Fatalf("db.Migrate() error = %v", err)
	}

	return NewRepo(database)
}
