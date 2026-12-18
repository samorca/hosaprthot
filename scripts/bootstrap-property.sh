#!/usr/bin/env bash

set -Eeuo pipefail

SCRIPT_DIR="$(
    cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1
    pwd
)"
PROJECT_ROOT="$(
    cd -- "${SCRIPT_DIR}/.." >/dev/null 2>&1
    pwd
)"

load_dotenv() {
    local env_file="${PROJECT_ROOT}/.env"
    if [[ -f "${env_file}" ]]; then
        printf '[bootstrap-property] loading environment from .env\n'
        # shellcheck disable=SC1090
        set -a
        source "${env_file}"
        set +a
    fi
}

require_command() {
    if ! command -v "$1" >/dev/null 2>&1; then
        printf '[bootstrap-property] ERROR: required command %q was not found in PATH\n' "$1" >&2
        exit 1
    fi
}

load_dotenv
require_command go

if [[ -x "${SCRIPT_DIR}/migrate.sh" ]]; then
    printf '[bootstrap-property] checking migration state\n'
    "${SCRIPT_DIR}/migrate.sh" version
fi

printf '[bootstrap-property] creating or verifying initial property membership\n'
(
    cd "${PROJECT_ROOT}"
    go run ./cmd/bootstrap-property
)
printf '[bootstrap-property] property bootstrap completed\n'
