#!/usr/bin/env bash

set -Eeuo pipefail

# =============================================================================
# GCIRH Initial Administrator Bootstrap
# =============================================================================
#
# Required:
#
#   BOOTSTRAP_ADMIN_EMAIL
#   BOOTSTRAP_ADMIN_PASSWORD
#   BOOTSTRAP_ADMIN_FIRST_NAME
#   BOOTSTRAP_ADMIN_LAST_NAME
#
# The database configuration is loaded by the Go application through the
# normal GCIRH configuration package.
#
# Usage:
#
#   ./scripts/bootstrap-admin.sh
#
# This script never prints the administrator password.
# =============================================================================


# -----------------------------------------------------------------------------
# Project paths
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
    printf '[bootstrap-admin] %s\n' "$*"
}

die() {
    printf '[bootstrap-admin] ERROR: %s\n' "$*" >&2
    exit 1
}


# -----------------------------------------------------------------------------
# Failure handling
# -----------------------------------------------------------------------------

on_error() {
    local exit_code=$?
    local line_number="${1:-unknown}"

    printf \
        '[bootstrap-admin] ERROR: command failed at line %s with exit code %s\n' \
        "${line_number}" \
        "${exit_code}" \
        >&2

    exit "${exit_code}"
}

trap 'on_error "$LINENO"' ERR


# -----------------------------------------------------------------------------
# Dependencies
# -----------------------------------------------------------------------------

require_command() {
    local command_name="$1"

    if ! command -v "${command_name}" >/dev/null 2>&1; then
        die "required command '${command_name}' was not found in PATH"
    fi
}


# -----------------------------------------------------------------------------
# Environment
# -----------------------------------------------------------------------------

load_dotenv() {
    local env_file="${PROJECT_ROOT}/.env"

    if [[ ! -f "${env_file}" ]]; then
        return
    fi

    info "loading environment from .env"

    # shellcheck disable=SC1090
    set -a
    source "${env_file}"
    set +a
}


require_variable() {
    local variable_name="$1"
    local value="${!variable_name:-}"

    if [[ -z "${value}" ]]; then
        die "${variable_name} is required"
    fi
}


# -----------------------------------------------------------------------------
# Bootstrap validation
# -----------------------------------------------------------------------------

validate_configuration() {
    require_variable \
        BOOTSTRAP_ADMIN_EMAIL

    require_variable \
        BOOTSTRAP_ADMIN_PASSWORD

    require_variable \
        BOOTSTRAP_ADMIN_FIRST_NAME

    require_variable \
        BOOTSTRAP_ADMIN_LAST_NAME

    if [[ "${#BOOTSTRAP_ADMIN_PASSWORD}" -lt 12 ]]; then
        die "BOOTSTRAP_ADMIN_PASSWORD must contain at least 12 characters"
    fi

    if [[ "${BOOTSTRAP_ADMIN_EMAIL}" != *@*.* ]]; then
        die "BOOTSTRAP_ADMIN_EMAIL does not look like a valid email address"
    fi
}


# -----------------------------------------------------------------------------
# Database migration check
# -----------------------------------------------------------------------------

check_migrations() {
    local migration_script="${SCRIPT_DIR}/migrate.sh"

    if [[ ! -x "${migration_script}" ]]; then
        info "migration runner not available; skipping migration status check"
        return
    fi

    info "checking database migration state"

    "${migration_script}" version
}


# -----------------------------------------------------------------------------
# Administrator bootstrap
# -----------------------------------------------------------------------------

run_bootstrap() {
    info "starting administrator bootstrap"

    # Do not use `set -x` around this command. Environment variables include
    # the bootstrap password and potentially database credentials.
    (
        cd "${PROJECT_ROOT}"
        go run ./cmd/bootstrap-admin
    )

    info "administrator bootstrap completed"
}


# -----------------------------------------------------------------------------
# Main
# -----------------------------------------------------------------------------

main() {
    require_command go

    load_dotenv

    validate_configuration

    check_migrations

    info "administrator email: ${BOOTSTRAP_ADMIN_EMAIL}"
    info "administrator name: ${BOOTSTRAP_ADMIN_FIRST_NAME} ${BOOTSTRAP_ADMIN_LAST_NAME}"

    run_bootstrap
}

main "$@"
