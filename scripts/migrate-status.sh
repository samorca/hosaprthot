#!/usr/bin/env bash

set -Eeuo pipefail

SCRIPT_DIR="$(
    cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1
    pwd
)"

MIGRATE_SCRIPT="${SCRIPT_DIR}/migrate.sh"

if [[ ! -x "${MIGRATE_SCRIPT}" ]]; then
    printf \
        '[migrate-status] ERROR: migration runner is not executable: %s\n' \
        "${MIGRATE_SCRIPT}" \
        >&2

    exit 1
fi

printf '[migrate-status] Current database migration version:\n'

exec "${MIGRATE_SCRIPT}" version
