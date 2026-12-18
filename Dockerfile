# syntax=docker/dockerfile:1

# =============================================================================
# Gold Crown Intl
# =============================================================================
#
# Build targets:
#
#   api
#   worker
#   bootstrap-admin
#   migrate
#
# Examples:
#
#   docker build --target api \
#       -t goldcrownintl/api:latest .
#
#   docker build --target worker \
#       -t goldcrownintl/worker:latest .
#
#   docker build --target bootstrap-admin \
#       -t goldcrownintl/bootstrap-admin:latest .
#
#   docker build --target migrate \
#       -t goldcrownintl/migrate:latest .
#
# =============================================================================


# =============================================================================
# Go build stage
# =============================================================================

FROM golang:1.27.3-bookworm AS go-builder

WORKDIR /src

ENV CGO_ENABLED=0
ENV GOOS=linux

# Download dependencies separately so dependency resolution remains cacheable
# when application source changes.
COPY go.mod go.sum ./

RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

# ---------------------------------------------------------------------------
# API
# ---------------------------------------------------------------------------

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build \
        -trimpath \
        -ldflags="-s -w" \
        -o /out/goldcrownintl-api \
        ./cmd/api

# ---------------------------------------------------------------------------
# Worker
# ---------------------------------------------------------------------------

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build \
        -trimpath \
        -ldflags="-s -w" \
        -o /out/goldcrownintl-worker \
        ./cmd/worker

# ---------------------------------------------------------------------------
# Administrator bootstrap
# ---------------------------------------------------------------------------

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build \
        -trimpath \
        -ldflags="-s -w" \
        -o /out/gcirh-bootstrap-admin \
        ./cmd/bootstrap-admin


# =============================================================================
# Migration CLI build stage
# =============================================================================

FROM golang:1.27.3-bookworm AS migrate-builder

ARG MIGRATE_VERSION=v4.19.1

RUN --mount=type=cache,target=/go/pkg/mod \
    GOBIN=/out \
    go install \
        -tags postgres \
        github.com/golang-migrate/migrate/v4/cmd/migrate@${MIGRATE_VERSION}


# =============================================================================
# Runtime base
# =============================================================================
#
# Debian slim gives us:
#
#   - CA certificates
#   - timezone database
#   - a conventional filesystem layout
#
# while excluding the Go toolchain and source tree.

FROM debian:bookworm-slim AS runtime-base

RUN apt-get update \
    && apt-get install \
        --yes \
        --no-install-recommends \
        ca-certificates \
        tzdata \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd \
        --system \
        --gid 10001 \
        goldcrownintl \
    && useradd \
        --system \
        --uid 10001 \
        --gid 10001 \
        --no-create-home \
        --home-dir /nonexistent \
        --shell /usr/sbin/nologin \
        goldcrownintl

WORKDIR /app

ENV TZ=UTC

USER 10001:10001


# =============================================================================
# API runtime
# =============================================================================

FROM runtime-base AS api

COPY --from=go-builder \
    --chown=10001:10001 \
    /out/goldcrownintl-api \
    /app/goldcrownintl-api

EXPOSE 8080

ENTRYPOINT ["/app/goldcrownintl-api"]


# =============================================================================
# Worker runtime
# =============================================================================

FROM runtime-base AS worker

COPY --from=go-builder \
    --chown=10001:10001 \
    /out/goldcrownintl-worker \
    /app/goldcrownintl-worker

ENTRYPOINT ["/app/goldcrownintl-worker"]


# =============================================================================
# Administrator bootstrap runtime
# =============================================================================

FROM runtime-base AS bootstrap-admin

COPY --from=go-builder \
    --chown=10001:10001 \
    /out/gcirh-bootstrap-admin \
    /app/gcirh-bootstrap-admin

ENTRYPOINT ["/app/gcirh-bootstrap-admin"]


# =============================================================================
# Migration runtime
# =============================================================================

FROM runtime-base AS migrate

COPY --from=migrate-builder \
    --chown=10001:10001 \
    /out/migrate \
    /app/migrate

COPY --chown=10001:10001 \
    migrations \
    /app/migrations

ENTRYPOINT ["/app/migrate"]
