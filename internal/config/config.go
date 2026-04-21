package config

import "os"

type Config struct {
	Addr           string
	SQLitePath     string
	MinIOEndpoint  string
	MinIOAccessKey string
	MinIOSecretKey string
	MinIOUseSSL    bool
	MinIOBucket    string
}

func Load() Config {
	return Config{
		Addr:       env("ADDR", ":8080"),
		SQLitePath: env("SQLITE_PATH", "./data.db"),

		MinIOEndpoint:  env("MINIO_ENDPOINT", "localhost:9000"),
		MinIOAccessKey: env("MINIO_ACCESS_KEY", "minioadmin"),
		MinIOSecretKey: env("MINIO_SECRET_KEY", "minioadmin"),
		MinIOUseSSL:    env("MINIO_USE_SSL", "") == "true",
		MinIOBucket:    env("MINIO_BUCKET", "videos"),
	}
}

func env(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}
