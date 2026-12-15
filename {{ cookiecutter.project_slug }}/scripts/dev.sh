#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

{% if cookiecutter.include_orm == "y" %}
echo "Applying migrations..."
go run ./cmd/migrate
{% endif %}

{% if cookiecutter.include_web == "y" %}
echo "Starting development server with air..."
exec air -c air.toml
{% elif cookiecutter.include_workers == "y" %}
echo "Starting worker..."
exec go run ./cmd/worker
{% elif cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y" %}
echo "Running CLI..."
exec go run ./cmd/cli
{% endif %}
