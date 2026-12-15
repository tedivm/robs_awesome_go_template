#!/usr/bin/env python3
"""Post-generation hook for Rob's Awesome Go Template."""

import os
import shutil
import subprocess


def remove_path(path):
    if os.path.exists(path):
        if os.path.isdir(path):
            shutil.rmtree(path)
            print("  Removed directory: " + path)
        else:
            os.remove(path)
            print("  Removed file: " + path)


def get_bool(value):
    return str(value).lower() == "y"


def main():
    include_web = get_bool("{{ cookiecutter.include_web }}")
    include_orm = get_bool("{{ cookiecutter.include_orm }}")
    include_cli_raw = get_bool("{{ cookiecutter.include_cli }}")
    include_workers = get_bool("{{ cookiecutter.include_workers }}")
    include_docker_raw = get_bool("{{ cookiecutter.include_docker }}")
    include_ai = get_bool("{{ cookiecutter.include_ai }}")
    include_frontend = get_bool("{{ cookiecutter.include_frontend }}")
    include_openspec = get_bool("{{ cookiecutter.include_openspec }}")
    license_type = "{{ cookiecutter.license }}"
    project_name = "{{ cookiecutter.project_name }}"
    project_slug = "{{ cookiecutter.project_slug }}"

    include_cli = include_cli_raw and include_orm
    has_docker = include_docker_raw and (include_web or include_cli or include_workers)
    has_frontend = include_frontend and include_web

    print("\n=== Post-generation cleanup ===\n")

    if include_frontend and not include_web:
        print("[frontend requires web] Removing frontend files (web is disabled)...")

    if not include_web:
        print("[web disabled] Removing web-related files...")
        remove_path("cmd/" + project_slug)
        remove_path("cmd/openapi")
        remove_path("internal/app")
        remove_path("internal/handler")
        remove_path("internal/renderer")
        remove_path("internal/client")
        remove_path("internal/middleware")
        remove_path("internal/service/auth.go")
        remove_path("test/app")
        remove_path("static")
        remove_path("air.toml")
        remove_path("docs/dev/api.md")
        remove_path("docs/dev/architecture.md")
        remove_path("docs/openapi.json")
        remove_path("scripts/check-openapi-drift.sh")
        remove_path("test/handler")
        remove_path("test/middleware")
        remove_path("test/template")
        if not include_cli:
            remove_path(".github/workflows/release.yaml")
            remove_path(".github/workflows/docker.yaml")
            remove_path(".github/workflows/build-release-check.yaml")
            remove_path(".goreleaser.yaml")
        if include_ai:
            remove_path(".agents/skills/adding-api-endpoints")

    if not include_web and not include_orm:
        remove_path(".github/workflows/contract.yaml")

    if not include_orm:
        print("[orm disabled] Removing ORM-related files...")
        remove_path("cmd/migrate")
        remove_path("internal/model")
        remove_path("internal/service")
        remove_path("internal/db")
        remove_path("internal/schema")
        remove_path("migrations")
        remove_path("tools")
        remove_path("atlas.hcl")
        remove_path("migrations")
        remove_path("docs/dev/database.md")
        remove_path("docs/dev/migrations.md")
        remove_path("test/service")
        remove_path("test/util")
        remove_path("docker-compose.pgtest.yaml")
        remove_path(".github/workflows/integration.yaml")
        remove_path("internal/handler/items.go")
        remove_path("internal/handler/auth.go")
        remove_path("internal/handler/errors.go")
        remove_path("internal/service/auth.go")
        remove_path("test/handler/items_test.go")
        remove_path("test/handler/contract_test.go")
        remove_path("scripts/generate-schema.sh")
        remove_path("scripts/check-schema-drift.sh")
        remove_path("scripts/check-migrations-immutable.sh")
        remove_path("scripts/new-migration.sh")
        if include_ai:
            remove_path(".agents/skills/creating-bun-models")
            remove_path(".agents/skills/managing-migrations")

    if (
        not include_ai
        and not include_orm
        or include_ai
        and not (include_web and include_orm)
    ):
        remove_path(".agents/skills/adding-new-entities")

    if not include_cli:
        if not include_cli_raw:
            print("[cli disabled] Removing CLI-related files...")
        else:
            print("[cli requires orm] Removing CLI-related files (ORM is disabled)...")
        remove_path("cmd/cli")
        remove_path("internal/cli")
        remove_path("docs/dev/cli.md")
        if not include_web:
            remove_path(".github/workflows/release.yaml")
            remove_path(".goreleaser.yaml")
        if include_ai:
            remove_path(".agents/skills/adding-cli-commands")

    if not include_workers:
        print("[workers disabled] Removing worker-related files...")
        remove_path("internal/worker")
        remove_path("cmd/worker")
        remove_path("docs/dev/workers.md")
        remove_path("test/worker")
        if include_ai:
            remove_path(".agents/skills/adding-background-tasks")

    if not has_docker:
        if not include_docker_raw:
            print("[docker disabled] Removing Docker-related files...")
        else:
            print(
                "[docker has no target] Removing Docker-related files (no web, cli, or workers)..."
            )
        remove_path("Dockerfile")
        remove_path("docker-compose.yaml")
        remove_path("docker-compose.prod.yaml")
        remove_path("docker-compose.pgtest.yaml")
        remove_path(".dockerignore")
        remove_path("scripts/dev.sh")
        remove_path("scripts/test-postgres.sh")
        remove_path("scripts/pg-test-clean.sh")
        remove_path(".github/workflows/docker.yaml")
        remove_path("docs/dev/docker.md")
        if include_ai:
            remove_path(".agents/skills/running-docker-services")

    if has_docker and not include_web and not include_workers:
        print(
            "[docker has no prod services] Removing production compose file (no web or workers)..."
        )
        remove_path("docker-compose.prod.yaml")

    if not has_frontend:
        if include_frontend:
            print("[frontend disabled] Removing frontend files (requires web)...")
        else:
            print("[frontend disabled] Removing frontend files...")
        remove_path("frontend")
        remove_path("cmd/" + project_slug + "/web.go")
        remove_path("cmd/" + project_slug + "/dist")
        remove_path("scripts/dev-local.sh")
        remove_path("scripts/test-e2e.sh")
        remove_path("docs/dev/frontend.md")
        remove_path("frontend/src/lib/api")
        if include_ai:
            remove_path(".agents/skills/frontend-best-practices")
    else:
        remove_path("internal/renderer")
        remove_path("test/template")
        remove_path("static/templates")

    if not include_openspec:
        print("[openspec disabled] Removing OpenSpec files...")
        remove_path("openspec")

    if not include_ai:
        print("[ai disabled] Removing AI-related files...")
        remove_path("AGENTS.md")
        remove_path(".agents")

    if license_type == "None":
        print("[no license] Removing LICENSE...")
        remove_path("LICENSE")

    dirs_to_check = [
        "cmd",
        "internal",
        "docs/dev",
        "test",
        "scripts",
        ".agents/skills",
        ".github/workflows",
        "tools",
    ]
    for directory in dirs_to_check:
        for root, dirs, files in os.walk(directory, topdown=False):
            if not os.path.exists(root):
                continue
            if not os.listdir(root):
                try:
                    os.rmdir(root)
                    print("  Removed empty directory: " + root)
                except OSError:
                    pass

    print("\n=== Running go mod tidy ===")
    try:
        result = subprocess.run(
            ["go", "mod", "tidy"], check=False, capture_output=True, text=True, timeout=180
        )
        if result.returncode != 0:
            print("Warning: go mod tidy failed:")
            print(result.stderr)
        else:
            print("go mod tidy completed successfully.")
    except FileNotFoundError:
        print("Warning: 'go' not found. Skipping go mod tidy.")
    except subprocess.TimeoutExpired:
        print("Warning: go mod tidy timed out.")

    print("\n=== Formatting with gofmt ===")
    try:
        result = subprocess.run(
            ["gofmt", "-w", "-s", "."], check=False, capture_output=True, text=True, timeout=60
        )
        if result.returncode != 0:
            print("Warning: gofmt failed:")
            print(result.stderr)
        else:
            print("gofmt completed successfully.")
    except FileNotFoundError:
        print("Warning: 'gofmt' not found. Skipping formatting.")

    yn = lambda v: "Yes" if v else "No"
    print("\n=== Generation complete: " + project_name + " ===")
    print("Slug: " + project_slug)
    print(
        "Web: "
        + yn(include_web)
        + " | ORM: "
        + yn(include_orm)
        + " | CLI: "
        + yn(include_cli)
        + " | Workers: "
        + yn(include_workers)
    )
    print(
        "Docker: "
        + yn(has_docker)
        + " | AI: "
        + yn(include_ai)
        + " | Frontend: "
        + yn(has_frontend)
        + " | OpenSpec: "
        + yn(include_openspec)
        + "\n"
    )


if __name__ == "__main__":
    main()
