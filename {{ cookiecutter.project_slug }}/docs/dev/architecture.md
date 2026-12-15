# Architecture

{{ cookiecutter.project_name }} is a Go {{ cookiecutter.go_version }} application generated from Rob's Awesome Go Template.

## Process and composition root

`cmd/{{ cookiecutter.project_slug }}/main.go` is a thin entry point: it loads and validates configuration, configures structured logging, installs signal handling, then hands control to `internal/app`.

```mermaid
graph LR
  CLI["cmd/{{ cookiecutter.project_slug }}"] --> APP["internal/app (composition root)"]
  APP --> DB["internal/db"]
  APP --> SVC["internal/service"]
  APP --> HTTP["Chi + Huma v2"]
  SVC --> DB
  HTTP --> SVC
```

`internal/app.Build` constructs dependencies in order and returns startup errors instead of calling `os.Exit`. `internal/app.Run` starts background workers and the HTTP listener, selects on context cancellation or listener failure, and always calls `Shutdown`. `Shutdown` runs named closers in dependency order: HTTP listener first, then background workers, then database connections, joining errors with `errors.Join`.

## Request flow

1. Middleware runs in order: recovery, request ID (echoed as `X-Request-ID`), request logging, slash normalization, Prometheus metrics, security headers, request timeout, CORS, throttling, and authentication.
2. Huma routes are built with the shared `handler.Config()` used by production, tests, and the OpenAPI generator. `FieldsOptionalByDefault` is `false`, so optional request fields must be marked explicitly.
3. Handlers stay thin and delegate to services. Services own validation, database access, transactions, and error sentinels; `handler.httpErr` maps sentinels to HTTP problem responses and logs unknown errors as generic 500s.
4. Unknown `/api/*` paths return `application/problem+json` 404 responses. Non-API 404s remain plain 404s unless the embedded frontend fallback is enabled.

## Configuration

Configuration comes from `configs/config.yaml`, `.env` when present, and `APP_` environment variables. A name containing `__` is split into path segments while preserving single underscores inside each segment: `APP_AUTH__JWT_SECRET` maps to `auth.jwt_secret`. A name with no `__` keeps the legacy behavior where every underscore becomes a dot.

Validation fails closed. Unknown auth methods and missing auth secrets are rejected; `auth_method: none` is allowed only when `server.environment` is `development`. Production validation additionally rejects development default secrets, default ports, and implicit database DSNs.

## Database and schema

{% if cookiecutter.include_orm == "y" %}
`internal/db` owns connections, SQLite pragmas, goose migrations, transactions, and dialect-independent error helpers. SQLite connections enable a busy timeout, immediate transactions, and WAL mode for file databases so concurrent tests and local runs behave reliably. PostgreSQL migrations acquire a session advisory lock and run under the configured migration timeout.

Migrations are embedded from `migrations/{pg,sqlite}` by `migrations/embed.go` and applied at startup (and by `cmd/migrate` and the CLI migrate command). The baseline is generated from bun models through `internal/schema` and `tools/schema-loader`; see [database.md](database.md) and [migrations.md](migrations.md).
{% endif %}{% if cookiecutter.include_web == "y" %}

## API contract

Huma derives the OpenAPI document from handler types and metadata. `cmd/openapi` writes `docs/openapi.json` without a database or listener. `test/handler/openapi_test.go` pins the document and `scripts/check-openapi-drift.sh` fails when it drifts. See [api.md](api.md).
{% endif %}{% if cookiecutter.include_frontend == "y" and cookiecutter.include_web == "y" %}

## Frontend

The SvelteKit SPA is built to `frontend/build` and copied into `cmd/{{ cookiecutter.project_slug }}/dist`, then served by `cmd/{{ cookiecutter.project_slug }}/web.go` from the Go binary. See [frontend.md](frontend.md).
{% endif %}

## Testing architecture

Tests mirror `internal/` under `test/`. Handler tests use the production `handler.Config()`. Contract tests walk the OpenAPI document to verify secured operations reject anonymous requests and invalid inputs return 422 problem responses. Database tests use `test/util.NewTestEnv` to create an isolated migrated database per test (SQLite file copy or per-test PostgreSQL database cloned from a per-package template). See [testing.md](testing.md).
