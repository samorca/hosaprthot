#!/usr/bin/env bash

set -Eeuo pipefail

# =============================================================================
# GCIRH Test Runner
# =============================================================================
#
# Usage:
#
#   ./scripts/test.sh
#
# Optional:
#
#   TEST_RACE=true ./scripts/test.sh
#   TEST_VERBOSE=true ./scripts/test.sh
#   TEST_COVERAGE=true ./scripts/test.sh
#   TEST_SKIP_VET=true ./scripts/test.sh
#   TEST_SKIP_BUILD=true ./scripts/test.sh
#
# =============================================================================


# -----------------------------------------------------------------------------
# Paths
# -----------------------------------------------------------------------------

readonly SCRIPT_DIR="$(
    cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1
    pwd
)"

readonly PROJECT_ROOT="$(
    cd -- "${SCRIPT_DIR}/.." >/dev/null 2>&1
    pwd
)"


# -----------------------------------------------------------------------------
# Logging
# -----------------------------------------------------------------------------

info() {
    printf '[test] %s\n' "$*"
}

die() {
    printf '[test] ERROR: %s\n' "$*" >&2
    exit 1
}


# -----------------------------------------------------------------------------
# Cleanup
# -----------------------------------------------------------------------------

TEMP_FILES=()

cleanup() {
    local file

    for file in "${TEMP_FILES[@]:-}"; do
        if [[ -n "${file}" && -f "${file}" ]]; then
            rm -f -- "${file}"
        fi
    done
}

trap cleanup EXIT


# -----------------------------------------------------------------------------
# Dependencies
# -----------------------------------------------------------------------------

require_command() {
    local name="$1"

    if ! command -v "${name}" >/dev/null 2>&1; then
        die "required command '${name}' was not found in PATH"
    fi
}


# -----------------------------------------------------------------------------
# Environment
# -----------------------------------------------------------------------------

load_test_environment() {
    local env_file=""

    if [[ -f "${PROJECT_ROOT}/.env.test" ]]; then
        env_file="${PROJECT_ROOT}/.env.test"
    elif [[ -f "${PROJECT_ROOT}/.env" ]]; then
        env_file="${PROJECT_ROOT}/.env"
    fi

    if [[ -n "${env_file}" ]]; then
        info "loading environment from $(basename "${env_file}")"

        set -a

        # shellcheck disable=SC1090
        source "${env_file}"

        set +a
    fi

    export APP_ENV="${APP_ENV:-test}"
}


# -----------------------------------------------------------------------------
# Formatting
# -----------------------------------------------------------------------------

check_formatting() {
    info "checking Go formatting"

    local unformatted

    unformatted="$(
        cd "${PROJECT_ROOT}"

        find . \
            -type f \
            -name '*.go' \
            -not -path './vendor/*' \
            -not -path './web/node_modules/*' \
            -print0 |
            xargs -0 gofmt -l
    )"

    if [[ -n "${unformatted}" ]]; then
        printf '%s\n' "${unformatted}" >&2

        die "Go files are not formatted; run gofmt before testing"
    fi

    info "Go formatting check passed"
}


# -----------------------------------------------------------------------------
# Module verification
# -----------------------------------------------------------------------------

verify_modules() {
    info "verifying Go module dependencies"

    (
        cd "${PROJECT_ROOT}"
        go mod verify
    )

    info "Go module verification passed"
}


# -----------------------------------------------------------------------------
# Static analysis
# -----------------------------------------------------------------------------

run_vet() {
    if [[ "${TEST_SKIP_VET:-false}" == "true" ]]; then
        info "TEST_SKIP_VET=true; skipping go vet"
        return
    fi

    info "running go vet"

    (
        cd "${PROJECT_ROOT}"
        go vet ./...
    )

    info "go vet passed"
}


# -----------------------------------------------------------------------------
# Tests
# -----------------------------------------------------------------------------

run_tests() {
    info "running Go tests"

    local args=(
        test
        ./...
        -count=1
    )

    if [[ "${TEST_VERBOSE:-false}" == "true" ]]; then
        args+=(
            -v
        )
    fi

    if [[ "${TEST_RACE:-false}" == "true" ]]; then
        args+=(
            -race
        )
    fi

    if [[ "${TEST_COVERAGE:-false}" == "true" ]]; then
        args+=(
            -cover
        )
    fi

    (
        cd "${PROJECT_ROOT}"
        go "${args[@]}"
    )

    info "Go tests passed"
}


# -----------------------------------------------------------------------------
# Command Build Verification
# -----------------------------------------------------------------------------

build_command() {
    local package="$1"
    local name="$2"

    local output

    output="$(
        mktemp \
            "${TMPDIR:-/tmp}/gcirh-${name}.XXXXXX"
    )"

    TEMP_FILES+=(
        "${output}"
    )

    info "building ${package}"

    (
        cd "${PROJECT_ROOT}"

        go build \
            -o "${output}" \
            "${package}"
    )

    info "${package} build passed"
}

verify_builds() {
    if [[ "${TEST_SKIP_BUILD:-false}" == "true" ]]; then
        info "TEST_SKIP_BUILD=true; skipping command builds"
        return
    fi

    build_command \
        "./cmd/api" \
        "api"

    build_command \
        "./cmd/worker" \
        "worker"

    build_command \
        "./cmd/bootstrap-admin" \
        "bootstrap-admin"
}


# -----------------------------------------------------------------------------
# Migration Verification
# -----------------------------------------------------------------------------

check_migration_pairs() {
    info "checking migration up/down pairs"

    local migrations_dir="${PROJECT_ROOT}/migrations"

    [[ -d "${migrations_dir}" ]] ||
        die "migrations directory does not exist"

    local failed=false
    local file
    local base
    local down_file
    local up_file

    while IFS= read -r -d '' file; do
        base="${file%.up.sql}"

        down_file="${base}.down.sql"

        if [[ ! -f "${down_file}" ]]; then
            printf \
                '[test] missing down migration for %s\n' \
                "$(basename "${file}")" \
                >&2

            failed=true
        fi
    done < <(
        find "${migrations_dir}" \
            -maxdepth 1 \
            -type f \
            -name '*.up.sql' \
            -print0
    )

    while IFS= read -r -d '' file; do
        base="${file%.down.sql}"

        up_file="${base}.up.sql"

        if [[ ! -f "${up_file}" ]]; then
            printf \
                '[test] missing up migration for %s\n' \
                "$(basename "${file}")" \
                >&2

            failed=true
        fi
    done < <(
        find "${migrations_dir}" \
            -maxdepth 1 \
            -type f \
            -name '*.down.sql' \
            -print0
    )

    if [[ "${failed}" == "true" ]]; then
        die "migration pair validation failed"
    fi

    info "migration pair validation passed"
}


# -----------------------------------------------------------------------------
# Shell Syntax
# -----------------------------------------------------------------------------

check_shell_scripts() {
    info "checking shell script syntax"

    local script

    while IFS= read -r -d '' script; do
        bash -n "${script}"
    done < <(
        find "${PROJECT_ROOT}/scripts" \
            -maxdepth 1 \
            -type f \
            -name '*.sh' \
            -print0
    )

    info "shell syntax check passed"
}


# -----------------------------------------------------------------------------
# Main
# -----------------------------------------------------------------------------

main() {
    require_command go
    require_command bash

    load_test_environment

    check_formatting

    verify_modules

    check_shell_scripts

    check_migration_pairs

    run_vet

    run_tests

    verify_builds

    info "all GCIRH checks passed"
}

main "$@"
