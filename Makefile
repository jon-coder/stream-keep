.PHONY: help minio run up down test

GOCACHE ?= /tmp/go-build-cache
GO ?= go
DOCKER_COMPOSE ?= docker compose

help:
	@printf "Available targets:\n"
	@printf "  make minio  Start MinIO in the background\n"
	@printf "  make run    Run the Go API locally\n"
	@printf "  make up     Start MinIO and then run the Go API\n"
	@printf "  make down   Stop MinIO containers\n"
	@printf "  make test   Run the Go test suite\n"

minio:
	$(DOCKER_COMPOSE) up -d

run:
	$(GO) run ./cmd/api

up: minio
	$(GO) run ./cmd/api

down:
	$(DOCKER_COMPOSE) down

test:
	GOCACHE=$(GOCACHE) $(GO) test ./...
