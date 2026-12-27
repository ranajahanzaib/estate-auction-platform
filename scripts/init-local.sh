#!/bin/sh
set -eu
mode=false
case "${1:-}" in
  "") ;;
  --demo) mode=true ;;
  *) echo "Usage: sh scripts/init-local.sh [--demo]" >&2; exit 1 ;;
esac
if [ -e .env ]; then
  echo ".env already exists; it was left unchanged." >&2
  exit 1
fi
command -v openssl >/dev/null || { echo "OpenSSL is required." >&2; exit 1; }
umask 077
db=$(openssl rand -hex 24)
storage=$(openssl rand -hex 24)
demo=""
if [ "$mode" = true ]; then demo=$(openssl rand -hex 24); fi
{
  printf 'POSTGRES_PASSWORD=%s\nMINIO_USER=lotnight\nMINIO_PASSWORD=%s\n' "$db" "$storage"
  printf 'WEB_ORIGIN=http://localhost:3000\nDEMO_MODE=%s\nDEMO_PASSWORD=%s\n' "$mode" "$demo"
  printf 'COOKIE_SECURE=false\nLOTNIGHT_HOST=localhost\n'
} > .env
echo "Created .env with local credentials."
