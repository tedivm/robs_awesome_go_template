#!/usr/bin/env bash
# Runs the Go test suite against an isolated PostgreSQL stack.
set -euo pipefail

cd "$(dirname "$0")/.."

compose_file="docker-compose.pgtest.yaml"
cleanup() {
  docker compose -f "$compose_file" down -v >/dev/null 2>&1 || true
}
trap cleanup EXIT

docker compose -f "$compose_file" up -d

for _ in $(seq 1 60); do
  if docker compose -f "$compose_file" exec -T db pg_isready -U postgres >/dev/null 2>&1; then
    break
  fi
  sleep 1
done

APP_DATABASE_DRIVER=postgres \
APP_DATABASE_DSN="postgres://postgres:postgres@localhost:5433/app?sslmode=disable" \
go test -race -count=1 -p 4 ./test/...
