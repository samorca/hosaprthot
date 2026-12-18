#!/usr/bin/env bash

set -Eeuo pipefail

# =============================================================================
# GCIRH Database Migration Runner
# =============================================================================
#
# Usage:
#
#   ./scripts/migrate.sh up
#   ./scripts/migrate.sh up 3
#
#   ./scripts/migrate.sh down
#   ./scripts/migrate.sh down 1
#
#   ./scripts/migrate.sh version
#
#   ./scripts/migrate.sh goto 17
#
#   ./scripts/migrate.sh force 17
#
#   ./scripts/migrate.sh drop
#
#   ./scripts/migrate.sh create create_example
#
#
# Database configuration:
#
# Option 1:
#
#   DATABASE_URL=postgres://user:password@host:5432/dbname?sslmode=disable
#
# Option 2:
#
#   DB_HOST
#   DB_PORT
#   DB_USER
#   DB_PASSWORD
#   DB_NAME
#   DB_SSLMODE
#
# This script never prints the resulting database URL because it may contain
# credentials.
# =============================================================================


# -----------------------------------------------------------------------------
# Constants
# -----------------------------------------------------------------------------

readonly SCRIPT_DIR="$(
    cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1
    pwd
)"

readonly PROJECT_ROOT="$(
    cd -- "${SCRIPT_DIR}/.." >/dev/null 2>&1
    pwd
)"

readonly MIGRATIONS_DIR="${PROJECT_ROOT}/migrations"
readonly MIGRATE_VERSION="v4.19.1"

readonly DEFAULT_DB_HOST="localhost"
readonly DEFAULT_DB_PORT="5432"
readonly DEFAULT_DB_USER="gcirh"
readonly DEFAULT_DB_NAME="gcirh"
readonly DEFAULT_DB_SSLMODE="disable"

readonly DEFAULT_LOCK_TIMEOUT="15"


# -----------------------------------------------------------------------------
# Logging
# -----------------------------------------------------------------------------

info() {
    printf '[migrate] %s\n' "$*"
}

warn() {
    printf '[migrate] WARNING: %s\n' "$*" >&2
}

die() {
    printf '[migrate] ERROR: %s\n' "$*" >&2
    exit 1
}


# -----------------------------------------------------------------------------
# Cleanup / failure diagnostics
# -----------------------------------------------------------------------------

on_error() {
    local exit_code=$?
    local line_number="${1:-unknown}"

    printf \
        '[migrate] ERROR: command failed at line %s with exit code %s\n' \
        "${line_number}" \
        "${exit_code}" \
        >&2

    exit "${exit_code}"
}

trap 'on_error "$LINENO"' ERR


# -----------------------------------------------------------------------------
# Dependency checks
# -----------------------------------------------------------------------------

require_command() {
    local command_name="$1"

    if ! command -v "${command_name}" >/dev/null 2>&1; then
        die "required command '${command_name}' was not found in PATH"
    fi
}


# -----------------------------------------------------------------------------
# Migration directory
# -----------------------------------------------------------------------------

validate_migrations_directory() {
    if [[ ! -d "${MIGRATIONS_DIR}" ]]; then
        die "migration directory does not exist: ${MIGRATIONS_DIR}"
    fi

    if ! find "${MIGRATIONS_DIR}" \
        -maxdepth 1 \
        -type f \
        -name '*.up.sql' \
        -print -quit |
        grep -q .
    then
        die "no .up.sql migrations were found in ${MIGRATIONS_DIR}"
    fi
}


# -----------------------------------------------------------------------------
# Environment loading
# -----------------------------------------------------------------------------

load_dotenv() {
    local env_file="${PROJECT_ROOT}/.env"

    if [[ ! -f "${env_file}" ]]; then
        return
    fi

    info "loading environment from .env"

    # Export variables defined by the project .env file.
    #
    # shellcheck disable=SC1090
    set -a
    source "${env_file}"
    set +a
}


# -----------------------------------------------------------------------------
# Database URL
# -----------------------------------------------------------------------------

urlencode() {
    local value="$1"
    local length="${#value}"
    local encoded=""
    local i
    local char
    local hex

    for ((i = 0; i < length; i++)); do
        char="${value:i:1}"

        case "${char}" in
            [a-zA-Z0-9.~_-])
                encoded+="${char}"
                ;;

            *)
                printf -v hex '%%%02X' "'${char}"
                encoded+="${hex}"
                ;;
        esac
    done

    printf '%s' "${encoded}"
}

build_database_url() {
    if [[ -n "${DATABASE_URL:-}" ]]; then
        printf '%s' "${DATABASE_URL}"
        return
    fi

    local host="${DB_HOST:-${DEFAULT_DB_HOST}}"
    local port="${DB_PORT:-${DEFAULT_DB_PORT}}"
    local user="${DB_USER:-${DEFAULT_DB_USER}}"
    local password="${DB_PASSWORD:-}"
    local database="${DB_NAME:-${DEFAULT_DB_NAME}}"
    local sslmode="${DB_SSLMODE:-${DEFAULT_DB_SSLMODE}}"

    [[ -n "${host}" ]] ||
        die "DB_HOST must not be empty"

    [[ "${port}" =~ ^[0-9]+$ ]] ||
        die "DB_PORT must be numeric"

    if ((port < 1 || port > 65535)); then
        die "DB_PORT must be between 1 and 65535"
    fi

    [[ -n "${user}" ]] ||
        die "DB_USER must not be empty"

    [[ -n "${database}" ]] ||
        die "DB_NAME must not be empty"

    case "${sslmode}" in
        disable | allow | prefer | require | verify-ca | verify-full)
            ;;

        *)
            die "DB_SSLMODE contains an unsupported value"
            ;;
    esac

    local encoded_user
    local encoded_password
    local encoded_database

    encoded_user="$(urlencode "${user}")"
    encoded_database="$(urlencode "${database}")"

    if [[ -n "${password}" ]]; then
        encoded_password="$(urlencode "${password}")"

        printf \
            'postgres://%s:%s@%s:%s/%s?sslmode=%s' \
            "${encoded_user}" \
            "${encoded_password}" \
            "${host}" \
            "${port}" \
            "${encoded_database}" \
            "${sslmode}"
    else
        printf \
            'postgres://%s@%s:%s/%s?sslmode=%s' \
            "${encoded_user}" \
            "${host}" \
            "${port}" \
            "${encoded_database}" \
            "${sslmode}"
    fi
}


# -----------------------------------------------------------------------------
# Input validation
# -----------------------------------------------------------------------------

require_nonnegative_integer() {
    local value="$1"
    local description="$2"

    if [[ ! "${value}" =~ ^[0-9]+$ ]]; then
        die "${description} must be a non-negative integer"
    fi
}

require_positive_integer() {
    local value="$1"
    local description="$2"

    require_nonnegative_integer \
        "${value}" \
        "${description}"

    if ((value == 0)); then
        die "${description} must be greater than zero"
    fi
}


# -----------------------------------------------------------------------------
# Migration execution
# -----------------------------------------------------------------------------

run_migrate() {
    local database_url="$1"
    shift

    local -a migrate_args=(
        -path "${MIGRATIONS_DIR}"
        -database "${database_url}"
        -lock-timeout "${MIGRATE_LOCK_TIMEOUT:-${DEFAULT_LOCK_TIMEOUT}}"
        "$@"
    )

    if command -v migrate >/dev/null 2>&1; then
        migrate "${migrate_args[@]}"
    else
        require_command go

        go run \
            -tags postgres \
            "github.com/golang-migrate/migrate/v4/cmd/migrate@${MIGRATE_VERSION}" \
            "${migrate_args[@]}"
    fi
}

run_migrate_create() {
    if command -v migrate >/dev/null 2>&1; then
        migrate create "$@"
    else
        require_command go

        go run \
            -tags postgres \
            "github.com/golang-migrate/migrate/v4/cmd/migrate@${MIGRATE_VERSION}" \
            create "$@"
    fi
}


# -----------------------------------------------------------------------------
# Commands
# -----------------------------------------------------------------------------

command_up() {
    local database_url="$1"
    local count="${2:-}"

    if [[ -n "${count}" ]]; then
        require_positive_integer \
            "${count}" \
            "migration count"

        info "applying next ${count} migration(s)"

        run_migrate \
            "${database_url}" \
            up \
            "${count}"
    else
        info "applying all pending migrations"

        run_migrate \
            "${database_url}" \
            up
    fi

    info "migration up completed"
}

command_down() {
    local database_url="$1"
    local count="${2:-1}"

    require_positive_integer \
        "${count}" \
        "migration count"

    warn "rolling back ${count} migration(s)"

    run_migrate \
        "${database_url}" \
        down \
        "${count}"

    info "migration rollback completed"
}

command_version() {
    local database_url="$1"

    info "reading migration version"

    run_migrate \
        "${database_url}" \
        version
}

command_goto() {
    local database_url="$1"
    local version="${2:-}"

    [[ -n "${version}" ]] ||
        die "goto requires a migration version"

    require_nonnegative_integer \
        "${version}" \
        "migration version"

    info "migrating database to version ${version}"

    run_migrate \
        "${database_url}" \
        goto \
        "${version}"

    info "migration goto completed"
}

command_force() {
    local database_url="$1"
    local version="${2:-}"

    [[ -n "${version}" ]] ||
        die "force requires a migration version"

    require_nonnegative_integer \
        "${version}" \
        "migration version"

    warn "forcing migration metadata to version ${version}"
    warn "force does not execute migration SQL"

    run_migrate \
        "${database_url}" \
        force \
        "${version}"

    info "migration version forced"
}

command_drop() {
    local database_url="$1"

    if [[ "${MIGRATE_ALLOW_DROP:-false}" != "true" ]]; then
        die "drop is disabled; set MIGRATE_ALLOW_DROP=true to enable it"
    fi

    warn "DROP WILL REMOVE ALL TABLES MANAGED BY THE DATABASE"
    warn "MIGRATE_ALLOW_DROP=true was supplied"

    run_migrate \
        "${database_url}" \
        drop \
        -f

    info "database schema dropped"
}

command_create() {
    local name="${1:-}"

    [[ -n "${name}" ]] ||
        die "create requires a migration name"

    if [[ ! "${name}" =~ ^[a-z0-9][a-z0-9_]*$ ]]; then
        die "migration name must contain lowercase letters, numbers, and underscores"
    fi

    info "creating migration '${name}'"

    run_migrate_create \
        -ext sql \
        -dir "${MIGRATIONS_DIR}" \
        -seq \
        -digits 6 \
        "${name}"
}


# -----------------------------------------------------------------------------
# Usage
# -----------------------------------------------------------------------------

usage() {
    cat <<'USAGE'
GCIRH migration runner

Usage:
  ./scripts/migrate.sh up [count]
  ./scripts/migrate.sh down [count]
  ./scripts/migrate.sh version
  ./scripts/migrate.sh goto <version>
  ./scripts/migrate.sh force <version>
  ./scripts/migrate.sh drop
  ./scripts/migrate.sh create <name>
  ./scripts/migrate.sh help

Examples:
  ./scripts/migrate.sh up
  ./scripts/migrate.sh up 2
  ./scripts/migrate.sh down 1
  ./scripts/migrate.sh version
  ./scripts/migrate.sh goto 17
  ./scripts/migrate.sh create create_example

Environment:
  DATABASE_URL

or:
  DB_HOST
  DB_PORT
  DB_USER
  DB_PASSWORD
  DB_NAME
  DB_SSLMODE

Optional:
  MIGRATE_LOCK_TIMEOUT=15
  MIGRATE_ALLOW_DROP=true
USAGE
}


# -----------------------------------------------------------------------------
# Main
# -----------------------------------------------------------------------------

main() {
    validate_migrations_directory

    load_dotenv

    local command="${1:-help}"

    case "${command}" in
        help | -h | --help)
            usage
            return
            ;;

        create)
            command_create "${2:-}"
            return
            ;;
    esac

    local database_url

    database_url="$(build_database_url)"

    case "${command}" in
        up)
            command_up \
                "${database_url}" \
                "${2:-}"
            ;;

        down)
            command_down \
                "${database_url}" \
                "${2:-1}"
            ;;

        version)
            command_version \
                "${database_url}"
            ;;

        goto)
            command_goto \
                "${database_url}" \
                "${2:-}"
            ;;

        force)
            command_force \
                "${database_url}" \
                "${2:-}"
            ;;

        drop)
            command_drop \
                "${database_url}"
            ;;

        *)
            usage
            die "unknown migration command: ${command}"
            ;;
    esac
}

main "$@"
