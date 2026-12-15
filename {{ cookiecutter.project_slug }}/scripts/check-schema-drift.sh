#!/usr/bin/env bash
# Fails when a freshly goose-migrated database differs from the model-derived
# Atlas schema. Requires the Atlas CLI v1.4.0 and goose on PATH.
#
#   ./scripts/check-schema-drift.sh sqlite
#   SCHEMA_DB_URL=postgres://... ATLAS_PG_DEV_URL=postgres://... \
#     ./scripts/check-schema-drift.sh postgres
set -euo pipefail

cd "$(dirname "$0")/.."

dialect="${1:-sqlite}"
ATLAS="${ATLAS:-atlas}"
GOOSE="${GOOSE:-goose}"

for tool in "$ATLAS" "$GOOSE"; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    echo "$tool not found on PATH" >&2
    exit 1
  fi
done

diff_file="$(mktemp)"
trap 'rm -f "$diff_file"' EXIT

case "$dialect" in
  sqlite)
    db="$(mktemp)"
    rm -f "$db"
    "$GOOSE" -dir migrations/sqlite sqlite3 "$db" up >/dev/null
{% raw %}
    "$ATLAS" schema diff \
      --env sqlite \
      --from "sqlite://file:$db?_fk=1" \
      --to "env://bun" \
      --exclude "goose_db_version" \
      --format '{{ sql . "" }}' >"$diff_file"
{% endraw %}
    ;;
  postgres)
    : "${SCHEMA_DB_URL:?SCHEMA_DB_URL is required for postgres}"
    : "${ATLAS_PG_DEV_URL:?ATLAS_PG_DEV_URL is required for postgres}"
    GOOSE_DRIVER=postgres GOOSE_DBSTRING="$SCHEMA_DB_URL" "$GOOSE" -dir migrations/pg up >/dev/null
{% raw %}
    "$ATLAS" schema diff \
      --env postgres \
      --from "$SCHEMA_DB_URL" \
      --to "env://bun" \
      --exclude "goose_db_version" \
      --exclude "public.goose_db_version" \
      --format '{{ sql . "" }}' >"$diff_file"
{% endraw %}
    ;;
  *)
    echo "unsupported dialect: $dialect" >&2
    exit 1
    ;;
esac

if [ -n "$(tr -d '[:space:]' <"$diff_file")" ]; then
  echo "schema drift detected:" >&2
  cat "$diff_file" >&2
  exit 1
fi
echo "$dialect schema matches the models"
