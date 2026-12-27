#!/bin/sh
set -eu
: "${1:?Usage: restore.sh backup.sql NEW_DATABASE_NAME}"
: "${2:?Provide a new database name}"
case "$2" in *[!a-zA-Z0-9_]*) echo 'Invalid database name' >&2; exit 1;; esac
docker compose exec -T postgres createdb -U lotnight "$2"
docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U lotnight "$2" < "$1"
