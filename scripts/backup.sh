#!/bin/sh
set -eu
out=${1:-lotnight-backup.sql}
docker compose exec -T postgres pg_dump -U lotnight --no-owner lotnight > "$out"
printf 'Database backup written to %s\n' "$out"
