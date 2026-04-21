package storage

import (
	"context"
	"io"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinIO struct {
	client *minio.Client
}

func New(endpoint, accessKey, secretKey string, useSSL bool) (*MinIO, error) {
	c, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, err
	}
	return &MinIO{client: c}, nil
}

func (m *MinIO) EnsureBucket(ctx context.Context, bucket string) error {
	exists, err := m.client.BucketExists(ctx, bucket)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	return m.client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
}

func (m *MinIO) Put(ctx context.Context, bucket, objectKey string, r io.Reader, size int64, contentType string) error {
	_, err := m.client.PutObject(ctx, bucket, objectKey, r, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	return err
}

func (m *MinIO) GetRange(ctx context.Context, bucket, objectKey string, start, end int64) (io.ReadCloser, error) {
	opts := minio.GetObjectOptions{}

	if err := opts.SetRange(start, end); err != nil {
		return nil, err
	}
	obj, err := m.client.GetObject(ctx, bucket, objectKey, opts)
	if err != nil {
		return nil, err
	}
	return obj, nil
}

func (m *MinIO) Delete(ctx context.Context, bucket, objectKey string) error {
	return m.client.RemoveObject(ctx, bucket, objectKey, minio.RemoveObjectOptions{})
}
