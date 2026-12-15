# {{ cookiecutter.project_name }}

{{ cookiecutter.project_description }}

[![Go Version](https://img.shields.io/badge/Go-{{ cookiecutter.go_version }}-00ADD8?style=flat-square&logo=go)](https://go.dev/)
[![Lint](https://github.com/{{ cookiecutter.github_org }}/{{ cookiecutter.project_slug }}/actions/workflows/lint.yaml/badge.svg)](https://github.com/{{ cookiecutter.github_org }}/{{ cookiecutter.project_slug }}/actions/workflows/lint.yaml)
[![Test](https://github.com/{{ cookiecutter.github_org }}/{{ cookiecutter.project_slug }}/actions/workflows/test.yaml/badge.svg)](https://github.com/{{ cookiecutter.github_org }}/{{ cookiecutter.project_slug }}/actions/workflows/test.yaml)
[![Build](https://github.com/{{ cookiecutter.github_org }}/{{ cookiecutter.project_slug }}/actions/workflows/build.yaml/badge.svg)](https://github.com/{{ cookiecutter.github_org }}/{{ cookiecutter.project_slug }}/actions/workflows/build.yaml)

## Tech Stack

- **Language:** Go {{ cookiecutter.go_version }}
{% if cookiecutter.include_web == "y" %}- **Web Framework:** [Huma v2](https://github.com/danielgtaylor/huma) + [Chi](https://github.com/go-chi/chi)
{% endif %}{% if cookiecutter.include_orm == "y" %}- **ORM:** [bun](https://github.com/uptrace/bun)
- **Migrations:** [goose](https://github.com/pressly/goose)
{% endif %}{% if cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y" %}- **CLI:** [cobra](https://github.com/spf13/cobra)
{% endif %}{% if cookiecutter.include_workers == "y" %}- **Workers:** [Asynq](https://github.com/hibiken/asynq)
{% endif %}{% if cookiecutter.include_frontend == "y" and cookiecutter.include_web == "y" %}- **Frontend:** SvelteKit static SPA embedded in the Go binary
{% endif %}- **Config:** [Koanf](https://github.com/knadh/koanf)
- **Logging:** `log/slog` (stdlib)
- **Testing:** testify + gotestsum

## Quick Start

### Prerequisites

- Go {{ cookiecutter.go_version }}+
- [Just](https://justfile.com/){% if cookiecutter.include_frontend == "y" and cookiecutter.include_web == "y" %}
- Node 26+{% endif %}{% if cookiecutter.include_docker == "y" and (cookiecutter.include_web == "y" or cookiecutter.include_workers == "y" or cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y") %}
- Docker + Docker Compose{% endif %}

### Setup

```bash
just install
cp .env.example .env
```

{% if cookiecutter.include_web == "y" %}
### Run

```bash
just run
```

The dev server listens on `http://localhost:8080`; interactive API docs are at `/docs`, with OpenAPI 3.1 at `/openapi.json`.
{% endif %}{% if cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y" %}
### CLI

```bash
just run-cli
```
{% endif %}{% if cookiecutter.include_workers == "y" %}
### Workers

```bash
just run-workers
```
{% endif %}{% if cookiecutter.include_frontend == "y" and cookiecutter.include_web == "y" %}
### Frontend

```bash
just frontend-build
just test-component
just test-e2e
```
{% endif %}{% if cookiecutter.include_docker == "y" and (cookiecutter.include_web == "y" or cookiecutter.include_workers == "y" or cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y") %}
### Docker

```bash
just docker-up
```
{% endif %}
### Test

```bash
just test
```

### Pre-commit Hooks (Optional)

```bash
pre-commit install
```

Runs golangci-lint v2 on new code, a failing gofmt check, `go vet`, `go mod tidy`, and shellcheck.

{% if cookiecutter.include_web == "y" %}
## API

The server exposes a REST API with automatic OpenAPI documentation.

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/v1/auth/login` | Exchange API key for a JWT |
| `GET` | `/api/v1/items` | List items (paginated) |
| `POST` | `/api/v1/items` | Create a new item |
| `GET` | `/api/v1/items/{id}` | Get item by ID |
| `PUT` | `/api/v1/items/{id}` | Update an item |
| `DELETE` | `/api/v1/items/{id}` | Delete an item |
| `GET` | `/health` | Health/readiness check |
| `GET` | `/metrics` | Prometheus metrics |
| `GET` | `/openapi.json` | OpenAPI 3.1 spec |

### Authentication

Authentication fails closed. The default `api_key` mode requires `APP_AUTH__JWT_SECRET` and `APP_AUTH__API_KEY`; request a token from `/api/v1/auth/login` with your API key and send it as `Authorization: Bearer <token>`. `auth_method: none` is permitted only in development.

### Pagination

List endpoints support `limit` (1–100, default 20) and `offset` (default 0) query parameters.
{% endif %}
## Configuration

Copy `.env.example` to `.env` and adjust settings. Environment variables use the `APP_` prefix; `__` splits nested keys (`APP_AUTH__JWT_SECRET`).

| Variable | Default | Description |
|----------|---------|-------------|
{% if cookiecutter.include_web == "y" %}| `APP_SERVER__PORT` | `8080` | HTTP port |
| `APP_SERVER__ENVIRONMENT` | `development` | Use `production` for strict validation |
{% endif %}{% if cookiecutter.include_orm == "y" %}| `APP_DATABASE__DRIVER` | `sqlite` | Database driver (`sqlite` or `postgres`) |
| `APP_DATABASE__DSN` | `app.db` | Database connection string |
{% endif %}{% if cookiecutter.include_workers == "y" %}| `APP_REDIS__ADDR` | `localhost:6379` | Redis address (for workers) |
{% endif %}| `APP_LOG__LEVEL` | `info` | Log level (`debug`, `info`, `warn`, `error`) |
{% if cookiecutter.include_web == "y" %}| `APP_AUTH__JWT_SECRET` | dev placeholder | JWT secret (production rejects placeholder) |
| `APP_AUTH__API_KEY` | dev placeholder | API key for `/api/v1/auth/login` |
{% endif %}
See [docs/dev/configuration.md](docs/dev/configuration.md) for all settings.

## Documentation

See [docs/dev/README.md](docs/dev/README.md) for architecture, API, database, testing, Docker, and workflow guides.

## License

{% if cookiecutter.license == "None" %}All Rights Reserved
{% else %}[{{ cookiecutter.license }}](LICENSE){% endif %}
