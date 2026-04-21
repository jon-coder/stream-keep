package videos

import (
	"context"
	"database/sql"
	"time"
)

type Video struct {
	ID          string
	Bucket      string
	ObjectKey   string
	SizeBytes   int64
	ContentType string
	Original    string
	CreatedAt   time.Time
}

type Repo struct {
	db *sql.DB
}

func NewRepo(db *sql.DB) *Repo { return &Repo{db: db} }

func (r *Repo) Insert(ctx context.Context, v Video) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO videos (id, bucket, object_key, size_bytes, content_type, original_name, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		v.ID, v.Bucket, v.ObjectKey, v.SizeBytes, v.ContentType, v.Original, v.CreatedAt.Format(time.RFC3339),
	)
	return err
}

func (r *Repo) Get(ctx context.Context, id string) (Video, error) {
	return getByQuery(ctx, r.db, `
		SELECT id, bucket, object_key, size_bytes, content_type, original_name, created_at
		FROM videos WHERE id = ?`, id)
}

func (r *Repo) List(ctx context.Context) ([]Video, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, bucket, object_key, size_bytes, content_type, original_name, created_at
		FROM videos
		ORDER BY datetime(created_at) DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var videos []Video
	for rows.Next() {
		v, err := scanVideo(rows)
		if err != nil {
			return nil, err
		}
		videos = append(videos, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return videos, nil
}

func (r *Repo) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM videos WHERE id = ?`, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func getByQuery(ctx context.Context, db *sql.DB, query string, args ...any) (Video, error) {
	row := db.QueryRowContext(ctx, query, args...)
	return scanVideo(row)
}

type scanner interface {
	Scan(dest ...any) error
}

func scanVideo(row scanner) (Video, error) {
	var v Video
	var created string
	if err := row.Scan(&v.ID, &v.Bucket, &v.ObjectKey, &v.SizeBytes, &v.ContentType, &v.Original, &created); err != nil {
		return Video{}, err
	}

	t, err := time.Parse(time.RFC3339, created)
	if err != nil {
		return Video{}, err
	}
	v.CreatedAt = t

	return v, nil
}
