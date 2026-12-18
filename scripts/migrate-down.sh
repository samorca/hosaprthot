#!/usr/bin/env bash

set -Eeuo pipefail

SCRIPT_DIR="$(
    cd -- "$(dirname -- "${BASH_SOURCE[0]}")" >/dev/null 2>&1
    pwd
)"

MIGRATE_SCRIPT="${SCRIPT_DIR}/migrate.sh"

if [[ ! -x "${MIGRATE_SCRIPT}" ]]; then
    printf \
        '[migrate-down] ERROR: migration runner is not executable: %s\n' \
        "${MIGRATE_SCRIPT}" \
        >&2

    exit 1
fi

count="${1:-1}"

if [[ ! "${count}" =~ ^[1-9][0-9]*$ ]]; then
    printf \
        '[migrate-down] ERROR: migration count must be a positive integer\n' \
        >&2

    exit 1
fi

printf \
    '[migrate-down] Rolling back %s migration(s)\n' \
    "${count}"

exec "${MIGRATE_SCRIPT}" down "${count}"
