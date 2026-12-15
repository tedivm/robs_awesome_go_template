#!/usr/bin/env bash
# Fails when an existing migration file is modified or deleted. New migration
# files are allowed. Pass the base revision to compare against.
#
#   ./scripts/check-migrations-immutable.sh origin/main
set -euo pipefail

cd "$(dirname "$0")/.."

base="${1:-origin/main}"

if [[ -z "$base" || "$base" =~ ^0+$ ]]; then
  echo "no base revision supplied; skipping immutability check"
  exit 0
fi

if ! git rev-parse --verify "$base" >/dev/null 2>&1; then
  echo "base revision not found: $base" >&2
  exit 1
fi

git diff --diff-filter=MDR --exit-code "$base"...HEAD -- 'migrations/**/*.sql'
