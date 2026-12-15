#!/usr/bin/env bash
# Fails when the committed OpenAPI document (and frontend types, if enabled)
# drifted from the Go source. Calls Go directly so it works on CI runners
# without just installed.
set -euo pipefail

cd "$(dirname "$0")/.."

tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT

cp docs/openapi.json "$tmpdir/schema.json"
go run ./cmd/openapi --out "$tmpdir/generated.json"

if ! diff -u "$tmpdir/schema.json" "$tmpdir/generated.json"; then
  echo "OpenAPI drift detected. Run 'just openapi' and commit the result." >&2
  exit 1
fi
{% if cookiecutter.include_frontend == "y" %}

cp frontend/src/lib/api/schema.d.ts "$tmpdir/schema.d.ts"
cd frontend
npx openapi-typescript src/lib/api/schema.json -o src/lib/api/schema.d.ts >/dev/null
if ! diff -u "$tmpdir/schema.d.ts" src/lib/api/schema.d.ts; then
  echo "Frontend API types drift detected. Run 'just openapi' and commit the result." >&2
  exit 1
fi
{% endif %}
echo "OpenAPI document is up to date"
