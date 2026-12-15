#!/usr/bin/env bash
# Creates one append-only goose migration in both dialects with the same
# sequential version and description.
#
#   ./scripts/new-migration.sh add_widget
#
# Atlas drafts the SQL from the bun models; this script renames the timestamped
# drafts to the next sequential version and re-hashes both atlas.sum files.
# Atlas output is a DRAFT: review the Down block, transaction annotations, and
# dialect-specific statements before committing.
set -euo pipefail

cd "$(dirname "$0")/.."

name="${1:?usage: new-migration.sh <snake_case_name>}"
if ! [[ "$name" =~ ^[a-z][a-z0-9_]*$ ]]; then
  echo "migration name must be snake_case: $name" >&2
  exit 1
fi

ATLAS="${ATLAS:-atlas}"
if ! command -v "$ATLAS" >/dev/null 2>&1; then
  echo "atlas CLI not found on PATH; install Atlas v1.4.0 or set ATLAS" >&2
  exit 1
fi

tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT

for dir in migrations/pg migrations/sqlite; do
  if find "$dir" -maxdepth 1 -name '*.sql' \
    ! -name '[0-9][0-9][0-9][0-9][0-9]_*.sql' | grep -q .; then
    echo "non-sequential or timestamped migration in $dir; resolve it first" >&2
    exit 1
  fi
done

pg_count="$(find migrations/pg -maxdepth 1 -name '[0-9][0-9][0-9][0-9][0-9]_*.sql' | wc -l | tr -d ' ')"
sqlite_count="$(find migrations/sqlite -maxdepth 1 -name '[0-9][0-9][0-9][0-9][0-9]_*.sql' | wc -l | tr -d ' ')"
if [[ "$pg_count" != "$sqlite_count" ]]; then
  echo "dialect directories differ: pg=$pg_count sqlite=$sqlite_count" >&2
  exit 1
fi

latest="$(find migrations/pg -maxdepth 1 -name '[0-9][0-9][0-9][0-9][0-9]_*.sql' \
  | sed -E 's#.*/([0-9]+)_.*#\1#' | sort -n | tail -1)"
next="$(printf '%05d' $((10#$latest + 1)))"

for dialect in postgres sqlite; do
  if [[ "$dialect" == "postgres" ]]; then
    dir="migrations/pg"
  else
    dir="migrations/sqlite"
  fi
  before="$tmpdir/before.$dialect"
  after="$tmpdir/after.$dialect"
  find "$dir" -maxdepth 1 -name '*.sql' | sort >"$before"
  if ! "$ATLAS" migrate diff "$name" --env "$dialect"; then
    echo "atlas migrate diff failed for $dialect" >&2
    exit 1
  fi
  find "$dir" -maxdepth 1 -name '*.sql' | sort >"$after"
  newest="$(comm -13 "$before" "$after" | head -1)"
  if [[ -z "$newest" ]]; then
    echo "atlas did not create a migration for $dialect (no schema change?)" >&2
    exit 1
  fi
  mv "$newest" "$dir/${next}_${name}.sql"
  "$ATLAS" migrate hash --env "$dialect"
done

echo "created ${next}_${name}.sql in both dialects"
echo "review: Down block, NO TRANSACTION, SQLite pragmas, data safety, atlas.sum"
