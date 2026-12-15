# Developer Documentation

Welcome to the developer guide for **{{ cookiecutter.project_name }}**.

## Quick Start

```bash
just install
cp .env.example .env
{% if cookiecutter.include_web == "y" %}just run{% elif cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y" %}just run-cli{% elif cookiecutter.include_workers == "y" %}just run-workers{% else %}just test{% endif %}
```

## Guides

| Guide | What it covers |
|-------|----------------|
{% if cookiecutter.include_web == "y" %}| [Architecture](architecture.md) | Composition root, request flow, config, and test topology |
{% endif %}| [Configuration](configuration.md) | Koanf YAML/env loading, validation, `CONFIG_PATH` |
| [Security](security.md) | Auth modes, CORS, headers, and secret handling |
| [Testing](testing.md) | Table tests, isolated test databases, contracts, snapshots |
| [Justfile](justfile.md) | Available development recipes |
| [GitHub](github.md) | Workflows, releases, Dependabot, and pre-commit |
{% if cookiecutter.include_web == "y" %}| [API](api.md) | Huma routes, OpenAPI contract, auth, and errors |
{% endif %}{% if cookiecutter.include_orm == "y" %}| [Database](database.md) | bun models, transactions, SQLite pragmas, error helpers |
| [Migrations](migrations.md) | Embedded goose migrations, schema parity, immutability |
{% endif %}{% if cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y" %}| [CLI](cli.md) | Cobra commands and migration subcommands |
{% endif %}{% if cookiecutter.include_workers == "y" %}| [Workers](workers.md) | Worker pools and Asynq tasks |
{% endif %}{% if cookiecutter.include_docker == "y" and (cookiecutter.include_web == "y" or cookiecutter.include_workers == "y" or cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y") %}| [Docker](docker.md) | Multi-stage builds, Compose dev/prod, runtime targets |
{% endif %}{% if cookiecutter.include_frontend == "y" and cookiecutter.include_web == "y" %}| [Frontend](frontend.md) | Embedded SvelteKit SPA, Vite proxy, OpenAPI types, Playwright |
{% endif %}

## Repository Layout

```text
cmd/                 entry points
internal/            application packages (not importable externally)
migrations/          embedded goose migrations{% if cookiecutter.include_orm == "y" %} (installed){% endif %}
configs/             YAML defaults
test/                tests mirroring internal/
docs/dev/            this documentation
scripts/             developer scripts
```

This project was generated from [Rob's Awesome Go Template](https://github.com/tedivm/robs_awesome_go_template).
