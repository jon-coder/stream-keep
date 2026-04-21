# Stream Keep - A Video Streaming in Go

`video-streaming-go` is a small Go web application for uploading, listing, deleting, and streaming videos backed by SQLite metadata and MinIO object storage.

The application now follows a more testable structure:

- server bootstrap is separated from `main`
- HTTP handlers depend on small interfaces
- the UI starts from a video library page
- the main flows are covered by automated tests

## Features

- Upload videos from the library page
- Browse uploaded videos in reverse chronological order
- Remove videos directly from the library
- Open a dedicated player page for each uploaded video
- Stream video content with HTTP byte-range support
- Run automated tests for helpers, repositories, handlers, and route wiring

## Requirements

- Go `1.25.4` or compatible with the module definition in [go.mod](/Users/joaopaulocamargo/Developer/video-streaming-go/go.mod)
- Docker and Docker Compose support to run MinIO locally

## Project Structure

- [cmd/api/main.go](/Users/joaopaulocamargo/Developer/video-streaming-go/cmd/api/main.go): application entry point
- [internal/app/app.go](/Users/joaopaulocamargo/Developer/video-streaming-go/internal/app/app.go): dependency wiring, router creation, and HTTP server construction
- [internal/http](/Users/joaopaulocamargo/Developer/video-streaming-go/internal/http): handlers, templates, and range logic
- [internal/videos](/Users/joaopaulocamargo/Developer/video-streaming-go/internal/videos): SQLite-backed video repository
- [internal/storage/minio.go](/Users/joaopaulocamargo/Developer/video-streaming-go/internal/storage/minio.go): MinIO object storage client
- [migrations/001_init.sql](/Users/joaopaulocamargo/Developer/video-streaming-go/migrations/001_init.sql): database schema
- [compose.yaml](/Users/joaopaulocamargo/Developer/video-streaming-go/compose.yaml): local MinIO container setup

## Configuration

The application reads the following environment variables:

| Variable           | Default          | Description                                |
| ------------------ | ---------------- | ------------------------------------------ |
| `ADDR`             | `:8080`          | HTTP listen address                        |
| `SQLITE_PATH`      | `./data.db`      | SQLite database file path                  |
| `MINIO_ENDPOINT`   | `localhost:9000` | MinIO API endpoint                         |
| `MINIO_ACCESS_KEY` | `minioadmin`     | MinIO access key                           |
| `MINIO_SECRET_KEY` | `minioadmin`     | MinIO secret key                           |
| `MINIO_USE_SSL`    | `false`          | Use TLS for MinIO when set to `true`       |
| `MINIO_BUCKET`     | `videos`         | Bucket name used to store uploaded objects |

## Local Setup

### 1. Start everything with Make

From the repository root:

```bash
make up
```

This command will:

- start MinIO in the background with Docker Compose
- run the Go API locally

By default, the app is available at [http://localhost:8080/videos](http://localhost:8080/videos).

### 2. Available Make targets

```bash
make help
```

Main targets:

- `make up`: start MinIO and run the API
- `make minio`: start only MinIO in the background
- `make run`: run only the Go API
- `make test`: run the full test suite
- `make down`: stop MinIO containers

### 3. MinIO endpoints

When MinIO is running, it is available at:

- API: `http://localhost:9000`
- Console: `http://localhost:9090`

Default credentials:

- user: `minioadmin`
- password: `minioadmin`

### 4. Run the application manually

```bash
go run ./cmd/api
```

This is equivalent to `make run`. The application will:

- open or create the SQLite database
- apply the migration in `migrations/001_init.sql`
- ensure the configured MinIO bucket exists
- start the HTTP server on `ADDR`

### 5. Optional custom configuration

Example:

```bash
ADDR=:8080 \
SQLITE_PATH=./data.db \
MINIO_ENDPOINT=localhost:9000 \
MINIO_ACCESS_KEY=minioadmin \
MINIO_SECRET_KEY=minioadmin \
MINIO_USE_SSL=false \
MINIO_BUCKET=videos \
go run ./cmd/api
```

## Testing

Run the complete test suite with:

```bash
make test
```

This target uses a writable local Go cache internally. If you prefer to run the command directly:

```bash
GOCACHE=/tmp/go-build-cache go test ./...
```

The automated tests cover:

- byte-range parsing
- upload helper behavior
- repository insert/get/list/delete operations
- handler responses for upload, library, delete, player, and streaming flows
- route registration and configuration loading

## Manual Verification Flow

After starting MinIO and the Go server:

1. Open [http://localhost:8080/videos](http://localhost:8080/videos).
2. Upload a video file from the library form.
3. Confirm the uploaded video appears in the list.
4. Click `Open player` and verify playback starts from the player page.
5. Return to the library and click `Remove`.
6. Confirm the video disappears from the list.

## Development Notes

- The application uses server-rendered HTML and keeps the frontend intentionally lightweight.
- HTTP handlers are designed around small interfaces so they can be tested without live MinIO during unit tests.
- Video streaming uses the `Range` header to support partial content responses.

## Stopping Local Services

To stop MinIO:

```bash
make down
```
