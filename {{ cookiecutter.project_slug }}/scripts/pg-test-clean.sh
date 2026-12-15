#!/usr/bin/env bash
# Drops leftover per-test databases created by direct `go test` runs.
set -euo pipefail

cd "$(dirname "$0")/.."

compose_file="docker-compose.pgtest.yaml"
if ! docker compose -f "$compose_file" ps --status running --quiet db >/dev/null 2>&1; then
  echo "pgtest database is not running; nothing to clean"
  exit 0
fi

dbs="$(docker compose -f "$compose_file" exec -T db psql -U postgres -d postgres -Atc \
  "SELECT datname FROM pg_database WHERE datname LIKE '{{ cookiecutter.project_slug }}_test_%' OR datname LIKE '{{ cookiecutter.project_slug }}_tpl_%'")"

if [[ -z "$dbs" ]]; then
  echo "no leftover test databases"
  exit 0
fi

while IFS= read -r db; do
  [[ -z "$db" ]] && continue
  echo "dropping $db"
  docker compose -f "$compose_file" exec -T db psql -U postgres -d postgres -c "DROP DATABASE IF EXISTS \"$db\" WITH (FORCE)"
done <<< "$dbs"
