#!/usr/bin/env bash

set -Eeuo pipefail

# =============================================================================
# GCIRH Build Script
# =============================================================================
#
# Builds:
#
#   bin/gcirh-api
#   bin/gcirh-worker
#   bin/gcirh-bootstrap-admin
#
# Usage:
#
#   ./scripts/build.sh
#
# Optional:
#
#   BUILD_RACE=true ./scripts/build.sh
#   BUILD_CGO_ENABLED=0 ./scripts/build.sh
#   BUILD_GOOS=linux BUILD_GOARCH=amd64 ./scripts/build.sh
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

readonly BUILD_DIR="${PROJECT_ROOT}/bin"


# -----------------------------------------------------------------------------
# Logging
# -----------------------------------------------------------------------------

info() {
    printf '[build] %s\n' "$*"
}

die() {
    printf '[build] ERROR: %s\n' "$*" >&2
    exit 1
}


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
# Build metadata
# -----------------------------------------------------------------------------

git_value() {
    local fallback="$1"
    shift

    if ! command -v git >/dev/null 2>&1; then
        printf '%s' "${fallback}"
        return
    fi

    local value

    if value="$(
        cd "${PROJECT_ROOT}"
        git "$@" 2>/dev/null
    )"; then
        if [[ -n "${value}" ]]; then
            printf '%s' "${value}"
            return
        fi
    fi

    printf '%s' "${fallback}"
}

resolve_version() {
    if [[ -n "${APP_VERSION:-}" ]]; then
        printf '%s' "${APP_VERSION}"
        return
    fi

    git_value \
        "dev" \
        describe \
        --tags \
        --always \
        --dirty
}

resolve_commit() {
    git_value \
        "unknown" \
        rev-parse \
        --short=12 \
        HEAD
}

resolve_build_time() {
    if [[ -n "${BUILD_TIME:-}" ]]; then
        printf '%s' "${BUILD_TIME}"
        return
    fi

    date -u '+%Y-%m-%dT%H:%M:%SZ'
}


# -----------------------------------------------------------------------------
# Go target configuration
# -----------------------------------------------------------------------------

configure_go_environment() {
    if [[ -n "${BUILD_GOOS:-}" ]]; then
        export GOOS="${BUILD_GOOS}"
    fi

    if [[ -n "${BUILD_GOARCH:-}" ]]; then
        export GOARCH="${BUILD_GOARCH}"
    fi

    if [[ -n "${BUILD_CGO_ENABLED:-}" ]]; then
        export CGO_ENABLED="${BUILD_CGO_ENABLED}"
    fi
}


# -----------------------------------------------------------------------------
# Pre-build verification
# -----------------------------------------------------------------------------

verify_modules() {
    info "verifying Go modules"

    (
        cd "${PROJECT_ROOT}"
        go mod verify
    )
}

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

        die "unformatted Go files found"
    fi
}


# -----------------------------------------------------------------------------
# Build
# -----------------------------------------------------------------------------

build_binary() {
    local package="$1"
    local output_name="$2"

    local version="$3"
    local commit="$4"
    local build_time="$5"

    local output="${BUILD_DIR}/${output_name}"

    local args=(
        build
        -trimpath
        -o "${output}"
    )

    if [[ "${BUILD_RACE:-false}" == "true" ]]; then
        args+=(
            -race
        )
    fi

    # These values are supplied to Go itself as build metadata. We do not
    # assume corresponding Go package variables exist, so no -X linker
    # assignments are made here.
    #
    # The application currently receives APP_VERSION through runtime
    # configuration. If a dedicated buildinfo package is introduced later,
    # linker injection can be added safely against known symbols.

    info "building ${package}"

    (
        cd "${PROJECT_ROOT}"

        APP_VERSION="${version}" \
        go "${args[@]}" "${package}"
    )

    [[ -f "${output}" ]] ||
        die "build did not produce ${output}"

    chmod +x "${output}"

    info "built ${output_name}"

    # Create sidecar build metadata without embedding secrets or environment
    # configuration in the executable.
    cat > "${output}.buildinfo" <<META
version=${version}
commit=${commit}
build_time=${build_time}
goos=${GOOS:-$(go env GOOS)}
goarch=${GOARCH:-$(go env GOARCH)}
META
}


# -----------------------------------------------------------------------------
# Build directory
# -----------------------------------------------------------------------------

prepare_build_directory() {
    info "preparing build directory"

    mkdir -p "${BUILD_DIR}"

    rm -f \
        "${BUILD_DIR}/gcirh-api" \
        "${BUILD_DIR}/gcirh-api.buildinfo" \
        "${BUILD_DIR}/gcirh-worker" \
        "${BUILD_DIR}/gcirh-worker.buildinfo" \
        "${BUILD_DIR}/gcirh-bootstrap-admin" \
        "${BUILD_DIR}/gcirh-bootstrap-admin.buildinfo"
}


# -----------------------------------------------------------------------------
# Summary
# -----------------------------------------------------------------------------

print_summary() {
    local version="$1"
    local commit="$2"
    local build_time="$3"

    info "build completed"
    info "version: ${version}"
    info "commit: ${commit}"
    info "build time: ${build_time}"

    printf '\nArtifacts:\n'

    for artifact in \
        gcirh-api \
        gcirh-worker \
        gcirh-bootstrap-admin
    do
        if [[ -f "${BUILD_DIR}/${artifact}" ]]; then
            printf '  %s\n' "bin/${artifact}"
        fi
    done
}


# -----------------------------------------------------------------------------
# Main
# -----------------------------------------------------------------------------

main() {
    require_command go

    configure_go_environment

    local version
    local commit
    local build_time

    version="$(resolve_version)"
    commit="$(resolve_commit)"
    build_time="$(resolve_build_time)"

    verify_modules

    check_formatting

    prepare_build_directory

    build_binary \
        "./cmd/api" \
        "gcirh-api" \
        "${version}" \
        "${commit}" \
        "${build_time}"

    build_binary \
        "./cmd/worker" \
        "gcirh-worker" \
        "${version}" \
        "${commit}" \
        "${build_time}"

    build_binary \
        "./cmd/bootstrap-admin" \
        "gcirh-bootstrap-admin" \
        "${version}" \
        "${commit}" \
        "${build_time}"

    print_summary \
        "${version}" \
        "${commit}" \
        "${build_time}"
}

main "$@"
