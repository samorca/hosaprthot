SHELL := /bin/bash

.DEFAULT_GOAL := help

APP_NAME := goldcrownintl

API_PACKAGE := ./cmd/api
WORKER_PACKAGE := ./cmd/worker
BOOTSTRAP_PACKAGE := ./cmd/bootstrap-admin

BIN_DIR := bin

API_BINARY := $(BIN_DIR)/gcirh-api
WORKER_BINARY := $(BIN_DIR)/gcirh-worker
BOOTSTRAP_BINARY := $(BIN_DIR)/gcirh-bootstrap-admin

KUBERNETES_DIR := deploy/kubernetes

DOCKER_API_IMAGE ?= goldcrownintl/api:latest
DOCKER_WORKER_IMAGE ?= goldcrownintl/worker:latest
DOCKER_BOOTSTRAP_IMAGE ?= goldcrownintl/bootstrap-admin:latest
DOCKER_MIGRATE_IMAGE ?= goldcrownintl/migrate:latest


# =============================================================================
# Help
# =============================================================================

.PHONY: help

help:
	@printf '\nGold Crown Intl development commands\n\n'
	@printf 'Development:\n'
	@printf '  make dev                 Start local development environment\n'
	@printf '  make api                 Run API locally\n'
	@printf '  make worker              Run worker locally\n'
	@printf '\n'
	@printf 'Quality:\n'
	@printf '  make fmt                 Format Go source\n'
	@printf '  make fmt-check           Check Go formatting\n'
	@printf '  make vet                 Run go vet\n'
	@printf '  make test                Run project test script\n'
	@printf '  make test-race           Run tests with race detector\n'
	@printf '  make test-coverage       Run tests with coverage\n'
	@printf '  make check               Format check, vet, and tests\n'
	@printf '\n'
	@printf 'Build:\n'
	@printf '  make build               Build all command binaries\n'
	@printf '  make build-api           Build API binary\n'
	@printf '  make build-worker        Build worker binary\n'
	@printf '  make build-bootstrap     Build bootstrap-admin binary\n'
	@printf '  make clean               Remove generated binaries\n'
	@printf '\n'
	@printf 'Database:\n'
	@printf '  make migrate-up          Apply all pending migrations\n'
	@printf '  make migrate-down        Roll back one migration\n'
	@printf '  make migrate-status      Show migration version\n'
	@printf '  make migrate-create NAME=create_example\n'
	@printf '  make migrate-goto VERSION=17\n'
	@printf '  make migrate-force VERSION=17\n'
	@printf '\n'
	@printf 'Docker Compose:\n'
	@printf '  make compose-up          Start local stack\n'
	@printf '  make compose-up-build    Build and start local stack\n'
	@printf '  make compose-down        Stop local stack\n'
	@printf '  make compose-logs        Follow API/worker logs\n'
	@printf '  make compose-ps          Show container state\n'
	@printf '  make compose-config      Validate Compose file\n'
	@printf '\n'
	@printf 'Container images:\n'
	@printf '  make image-api           Build API image\n'
	@printf '  make image-worker        Build worker image\n'
	@printf '  make image-bootstrap     Build bootstrap-admin image\n'
	@printf '  make image-migrate       Build migration image\n'
	@printf '  make images              Build all images\n'
	@printf '\n'
	@printf 'Kubernetes:\n'
	@printf '  make k8s-render          Render Kustomize manifests\n'
	@printf '  make k8s-validate        Client-side validate manifests\n'
	@printf '  make k8s-namespace       Apply namespace\n'
	@printf '  make k8s-apply           Apply default deployment\n'
	@printf '  make k8s-bootstrap       Run bootstrap-admin Job manifest\n'
	@printf '  make k8s-delete          Delete default deployment\n'
	@printf '\n'
	@printf 'Administration:\n'
	@printf '  make bootstrap-admin     Run bootstrap-admin script\n'
	@printf '\n'


# =============================================================================
# Development
# =============================================================================

.PHONY: dev api worker bootstrap-admin

dev:
	./scripts/dev.sh

api:
	go run $(API_PACKAGE)

worker:
	go run $(WORKER_PACKAGE)

bootstrap-admin:
	./scripts/bootstrap-admin.sh


# =============================================================================
# Formatting / Static Analysis
# =============================================================================

.PHONY: fmt fmt-check vet check

fmt:
	@find . \
		-type f \
		-name '*.go' \
		-not -path './vendor/*' \
		-not -path './web/node_modules/*' \
		-print0 \
		| xargs -0 gofmt -w

fmt-check:
	@files="$$(find . \
		-type f \
		-name '*.go' \
		-not -path './vendor/*' \
		-not -path './web/node_modules/*' \
		-print0 \
		| xargs -0 gofmt -l)"; \
	if [[ -n "$$files" ]]; then \
		printf '%s\n' "$$files"; \
		printf '\nGo formatting check failed.\n' >&2; \
		exit 1; \
	fi
	@printf 'Go formatting check passed.\n'

vet:
	go vet ./...

check: fmt-check vet test


# =============================================================================
# Tests
# =============================================================================

.PHONY: test test-race test-coverage

test:
	./scripts/test.sh

test-race:
	TEST_RACE=true ./scripts/test.sh

test-coverage:
	TEST_COVERAGE=true ./scripts/test.sh


# =============================================================================
# Go Module
# =============================================================================

.PHONY: mod-download mod-tidy mod-verify

mod-download:
	go mod download

mod-tidy:
	go mod tidy

mod-verify:
	go mod verify


# =============================================================================
# Build
# =============================================================================

.PHONY: build build-api build-worker build-bootstrap clean

build:
	./scripts/build.sh

$(BIN_DIR):
	mkdir -p $(BIN_DIR)

build-api: | $(BIN_DIR)
	go build -trimpath -o $(API_BINARY) $(API_PACKAGE)

build-worker: | $(BIN_DIR)
	go build -trimpath -o $(WORKER_BINARY) $(WORKER_PACKAGE)

build-bootstrap: | $(BIN_DIR)
	go build -trimpath -o $(BOOTSTRAP_BINARY) $(BOOTSTRAP_PACKAGE)

clean:
	rm -rf $(BIN_DIR)


# =============================================================================
# Database Migrations
# =============================================================================

.PHONY: migrate-up migrate-down migrate-status
.PHONY: migrate-create migrate-goto migrate-force

migrate-up:
	./scripts/migrate.sh up

migrate-down:
	./scripts/migrate-down.sh 1

migrate-status:
	./scripts/migrate-status.sh

migrate-create:
	@if [[ -z "$(NAME)" ]]; then \
		printf 'Usage: make migrate-create NAME=create_example\n' >&2; \
		exit 1; \
	fi
	./scripts/migrate.sh create "$(NAME)"

migrate-goto:
	@if [[ -z "$(VERSION)" ]]; then \
		printf 'Usage: make migrate-goto VERSION=17\n' >&2; \
		exit 1; \
	fi
	./scripts/migrate.sh goto "$(VERSION)"

migrate-force:
	@if [[ -z "$(VERSION)" ]]; then \
		printf 'Usage: make migrate-force VERSION=17\n' >&2; \
		exit 1; \
	fi
	./scripts/migrate.sh force "$(VERSION)"


# =============================================================================
# Docker Compose
# =============================================================================

.PHONY: compose-config compose-up compose-up-build
.PHONY: compose-down compose-logs compose-ps compose-restart

compose-config:
	docker compose config

compose-up:
	docker compose up -d

compose-up-build:
	docker compose up --build -d

compose-down:
	docker compose down

compose-logs:
	docker compose logs -f api worker

compose-ps:
	docker compose ps

compose-restart:
	docker compose restart api worker


# =============================================================================
# Docker Images
# =============================================================================

.PHONY: image-api image-worker image-bootstrap image-migrate images

image-api:
	docker build \
		--target api \
		-t $(DOCKER_API_IMAGE) \
		.

image-worker:
	docker build \
		--target worker \
		-t $(DOCKER_WORKER_IMAGE) \
		.

image-bootstrap:
	docker build \
		--target bootstrap-admin \
		-t $(DOCKER_BOOTSTRAP_IMAGE) \
		.

image-migrate:
	docker build \
		--target migrate \
		-t $(DOCKER_MIGRATE_IMAGE) \
		.

images: image-api image-worker image-bootstrap image-migrate


# =============================================================================
# Kubernetes
# =============================================================================

.PHONY: k8s-render k8s-validate k8s-namespace
.PHONY: k8s-apply k8s-delete k8s-bootstrap

k8s-render:
	kubectl kustomize $(KUBERNETES_DIR)

k8s-validate:
	kubectl apply \
		--dry-run=client \
		-k $(KUBERNETES_DIR)

k8s-namespace:
	kubectl apply \
		-f $(KUBERNETES_DIR)/namespace.yaml

k8s-apply:
	kubectl apply \
		-k $(KUBERNETES_DIR)

k8s-delete:
	kubectl delete \
		-k $(KUBERNETES_DIR)

k8s-bootstrap:
	kubectl apply \
		-f $(KUBERNETES_DIR)/bootstrap-admin-job.yaml


# =============================================================================
# Convenience
# =============================================================================

.PHONY: status

status:
	@printf '\nDocker Compose:\n'
	@docker compose ps || true
	@printf '\nMigration:\n'
	@./scripts/migrate-status.sh || true
	@printf '\n'
