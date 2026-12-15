#!/usr/bin/env bash
# Local development without Docker: build the embedded SPA, apply migrations,
# then run the Go server with air and Vite with HMR. Both children are stopped
# when this script exits.
set -euo pipefail

cd "$(dirname "$0")/.."

if ! command -v npm >/dev/null 2>&1; then
  echo "npm is required; install Node and run 'just frontend-install'" >&2
  exit 1
fi

if [ ! -d frontend/node_modules ]; then
  (cd frontend && npm ci)
fi
(cd frontend && npm run build)
mkdir -p cmd/{{ cookiecutter.project_slug }}/dist
find cmd/{{ cookiecutter.project_slug }}/dist -mindepth 1 ! -name .keep -delete
cp -R frontend/build/. cmd/{{ cookiecutter.project_slug }}/dist/
{% if cookiecutter.include_orm == "y" %}
go run ./cmd/migrate
{% endif %}

air_pid=""
vite_pid=""

kill_tree() {
  local pid=$1 child
  for child in $(pgrep -P "$pid" 2>/dev/null || true); do
    kill_tree "$child"
  done
  kill "$pid" 2>/dev/null || true
}

cleanup() {
  trap - EXIT INT TERM
  [ -n "$air_pid" ] && kill_tree "$air_pid"
  [ -n "$vite_pid" ] && kill_tree "$vite_pid"
  wait 2>/dev/null || true
}
trap cleanup EXIT INT TERM

AIR_VERSION="v1.67.5"
air_bin="$PWD/tmp/tools/air"
if [ ! -x "$air_bin" ]; then
  mkdir -p "$PWD/tmp/tools"
  GOBIN="$PWD/tmp/tools" go install "github.com/air-verse/air@${AIR_VERSION}"
fi

"$air_bin" -c air.toml &
air_pid=$!

(cd frontend && npm run dev) &
vite_pid=$!

while kill -0 "$air_pid" 2>/dev/null && kill -0 "$vite_pid" 2>/dev/null; do
  sleep 1
done
