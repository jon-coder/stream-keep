package config

import "testing"

func TestLoadUsesEnvironmentVariables(t *testing.T) {
	t.Setenv("ADDR", ":9090")
	t.Setenv("SQLITE_PATH", "/tmp/custom.db")
	t.Setenv("MINIO_ENDPOINT", "minio.internal:9000")
	t.Setenv("MINIO_ACCESS_KEY", "key")
	t.Setenv("MINIO_SECRET_KEY", "secret")
	t.Setenv("MINIO_USE_SSL", "true")
	t.Setenv("MINIO_BUCKET", "archive")

	cfg := Load()

	if cfg.Addr != ":9090" {
		t.Fatalf("Addr = %q, want %q", cfg.Addr, ":9090")
	}
	if cfg.SQLitePath != "/tmp/custom.db" {
		t.Fatalf("SQLitePath = %q, want %q", cfg.SQLitePath, "/tmp/custom.db")
	}
	if cfg.MinIOEndpoint != "minio.internal:9000" {
		t.Fatalf("MinIOEndpoint = %q", cfg.MinIOEndpoint)
	}
	if cfg.MinIOAccessKey != "key" || cfg.MinIOSecretKey != "secret" {
		t.Fatalf("unexpected credentials: %#v", cfg)
	}
	if !cfg.MinIOUseSSL {
		t.Fatalf("MinIOUseSSL = false, want true")
	}
	if cfg.MinIOBucket != "archive" {
		t.Fatalf("MinIOBucket = %q, want %q", cfg.MinIOBucket, "archive")
	}
}
