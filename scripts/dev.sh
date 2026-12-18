#!/usr/bin/env bash

set -Eeuo pipefail

readonly SCRIPT_DIR="$(
    cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1
    pwd
)"

readonly PROJECT_ROOT="$(
    cd -- "${SCRIPT_DIR}/.." >/dev/null 2>&1
    pwd
)"

API_PID=""
WORKER_PID=""

info() {
    printf '[dev] %s\n' "$*"
}

warn() {
    printf '[dev] WARNING: %s\n' "$*" >&2
}

die() {
    printf '[dev] ERROR: %s\n' "$*" >&2
    exit 1
}

require_command() {
    local name="$1"

    command -v "${name}" >/dev/null 2>&1 ||
        die "required command '${name}' was not found"
}

load_dotenv() {
    local env_file="${PROJECT_ROOT}/.env"

    if [[ ! -f "${env_file}" ]]; then
        return
    fi

    info "loading .env"

    set -a

    # shellcheck disable=SC1090
    source "${env_file}"

    set +a
}

docker_compose() {
    docker compose \
        -f "${PROJECT_ROOT}/docker-compose.yml" \
        "$@"
}

cleanup() {
    local exit_code=$?

    trap - EXIT INT TERM

    info "stopping development processes"

    if [[ -n "${API_PID}" ]] &&
        kill -0 "${API_PID}" 2>/dev/null
    then
        kill -TERM "${API_PID}" 2>/dev/null || true
    fi

    if [[ -n "${WORKER_PID}" ]] &&
        kill -0 "${WORKER_PID}" 2>/dev/null
    then
        kill -TERM "${WORKER_PID}" 2>/dev/null || true
    fi

    if [[ -n "${API_PID}" ]]; then
        wait "${API_PID}" 2>/dev/null || true
    fi

    if [[ -n "${WORKER_PID}" ]]; then
        wait "${WORKER_PID}" 2>/dev/null || true
    fi

    info "development processes stopped"

    exit "${exit_code}"
}

trap cleanup EXIT INT TERM

start_dependencies() {
    if [[ "${DEV_SKIP_DOCKER:-false}" == "true" ]]; then
        info "DEV_SKIP_DOCKER=true; skipping Docker Compose"
        return
    fi

    require_command docker

    info "starting development dependencies"

    docker_compose up -d
}

run_migrations() {
    if [[ "${DEV_SKIP_MIGRATIONS:-false}" == "true" ]]; then
        info "DEV_SKIP_MIGRATIONS=true; skipping migrations"
        return
    fi

    local migration_script="${SCRIPT_DIR}/migrate.sh"

    [[ -x "${migration_script}" ]] ||
        die "migration runner is missing or not executable"

    info "applying database migrations"

    "${migration_script}" up
}

build_check() {
    info "checking API build"

    (
        cd "${PROJECT_ROOT}"
        go build ./cmd/api
    )

    info "checking worker build"

    (
        cd "${PROJECT_ROOT}"
        go build ./cmd/worker
    )
}

start_api() {
    info "starting API"

    (
        cd "${PROJECT_ROOT}"

        exec go run ./cmd/api
    ) &

    API_PID=$!

    info "API process started with PID ${API_PID}"
}

start_worker() {
    if [[ "${DEV_SKIP_WORKER:-false}" == "true" ]]; then
        info "DEV_SKIP_WORKER=true; worker disabled"
        return
    fi

    info "starting worker"

    (
        cd "${PROJECT_ROOT}"

        exec go run ./cmd/worker
    ) &

    WORKER_PID=$!

    info "worker process started with PID ${WORKER_PID}"
}

wait_for_processes() {
    while true; do
        if [[ -n "${API_PID}" ]] &&
            ! kill -0 "${API_PID}" 2>/dev/null
        then
            wait "${API_PID}"
            local status=$?

            if ((status != 0)); then
                return "${status}"
            fi

            die "API process stopped unexpectedly"
        fi

        if [[ -n "${WORKER_PID}" ]] &&
            ! kill -0 "${WORKER_PID}" 2>/dev/null
        then
            wait "${WORKER_PID}"
            local status=$?

            if ((status != 0)); then
                return "${status}"
            fi

            die "worker process stopped unexpectedly"
        fi

        sleep 1
    done
}

main() {
    require_command go

    load_dotenv

    start_dependencies

    run_migrations

    build_check

    start_api

    start_worker

    info "GCIRH development environment is running"

    if [[ -n "${WORKER_PID}" ]]; then
        info "API PID=${API_PID}; worker PID=${WORKER_PID}"
    else
        info "API PID=${API_PID}"
    fi

    info "press Ctrl+C to stop"

    wait_for_processes
}

main "$@"
