# Agent Instructions

You must always follow the best practices outlined in this document. If there is a valid reason why you cannot follow one of these practices, you must inform the user and document the reasons.

Before beginning any task, review the documentation (`docs/dev/` and `README.md`), existing tests, and the `justfile` to understand available dev tools. Review code related to your request to understand preferred style: review other handlers before creating a new one{% if cookiecutter.include_orm == "y" %}, review existing models before adding a new model{% endif %}, and review existing tests before writing new tests.

## Project Overview

{{ cookiecutter.project_name }} is a Go project built with modern, idiomatic conventions.{% if cookiecutter.include_web == "y" %} It uses a layered architecture: handlers (HTTP) → services (business logic) → database, composed in `internal/app`.{% endif %}{% if cookiecutter.include_orm == "y" and cookiecutter.include_web != "y" %} It uses a layered architecture: services (business logic) → database.{% endif %}

### Tech Stack

| Area | Technology | Purpose |
|------|-----------|---------|
{% if cookiecutter.include_web == "y" %}| Router | [Chi](https://github.com/go-chi/chi) v5 | HTTP routing and middleware |
| API | [Huma](https://github.com/danielgtaylor/huma) v2 | OpenAPI-first API with auto-validation |
{% endif %}{% if cookiecutter.include_orm == "y" %}| ORM | [bun](https://github.com/uptrace/bun) v1 | SQL-first ORM |
| Migrations | [goose](https://github.com/pressly/goose) v3 | Embedded versioned SQL migrations |
{% endif %}| Config | [Koanf](https://github.com/knadh/koanf) | YAML + env var configuration |
{% if cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y" %}| CLI | [cobra](https://github.com/spf13/cobra) | Command-line interface |
{% endif %}{% if cookiecutter.include_workers == "y" %}| Workers | [asynq](https://github.com/hibiken/asynq) + Go channels | Distributed and local background tasks |
{% endif %}| Testing | [testify](https://github.com/stretchr/testify) + stdlib `testing` | Table-driven tests, assertions |
| Logging | `log/slog` (stdlib) | Structured logging |
| Linting | [golangci-lint](https://github.com/golangci/golangci-lint) v2 | Multi-linter with caching |
| Task Runner | [just](https://justfile.com/) | Dev task orchestration |
{% if cookiecutter.include_docker == "y" and (cookiecutter.include_web == "y" or cookiecutter.include_workers == "y" or cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y") %}| Docker | Multi-stage build + distroless nonroot runtime | Production container images |
{% endif %}{% if cookiecutter.include_frontend == "y" and cookiecutter.include_web == "y" %}| Frontend | SvelteKit 3 + Vite 8 | Static SPA embedded in the Go binary |
{% endif %}

### Architecture Rules

{% if cookiecutter.include_web == "y" %}
- Entry points are thin: config/logging/signal handling in `cmd/{{ cookiecutter.project_slug }}/main.go`, lifecycle and construction in `internal/app`.
- `internal/app.Build` creates dependencies and returns errors; `Run` starts workers and HTTP; `Shutdown` closes in dependency order (HTTP → workers → database).
- Huma configuration lives in `handler.Config()` and is shared by production, tests, and `cmd/openapi`. `FieldsOptionalByDefault` is `false`; mark optional fields explicitly.
- Handlers stay thin over services; `handler.httpErr` maps sentinels to problem responses and logs unknown errors.
{% endif %}{% if cookiecutter.include_orm == "y" %}
- `internal/db` owns connections, SQLite pragmas, migrations, transactions, and error helpers. Services receive dependencies explicitly through `service.NewServices`; do not use package globals.
- Migrations are embedded and append-only. Never edit or delete an applied migration; add a new one with `just migrate-create`. Both dialects must keep matching versions.
- Tests use real goose migrations through `test/util.NewTestEnv` (isolated database per test), not model DDL.
{% endif %}{% if cookiecutter.include_frontend == "y" and cookiecutter.include_web == "y" %}
- The SvelteKit build is embedded from `cmd/{{ cookiecutter.project_slug }}/dist`; keep `.keep` tracked and generated files ignored. `just frontend-clean` must preserve the embed directory.
- Build with `just frontend-build`; interactive elements need `data-testid`; Vite proxies `/api` and `/ws` to `:8080`.
{% endif %}

### Project Layout

```text
{% if cookiecutter.include_web == "y" %}cmd/{{ cookiecutter.project_slug }}/         Web server entry point
{% endif %}{% if cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y" %}cmd/cli/                    CLI entry point
{% endif %}{% if cookiecutter.include_workers == "y" %}cmd/worker/                 Worker entry point
{% endif %}{% if cookiecutter.include_orm == "y" %}cmd/migrate/                Embedded migration command
{% endif %}{% if cookiecutter.include_web == "y" %}cmd/openapi/                OpenAPI document generator
{% endif %}{% if cookiecutter.include_web == "y" %}internal/app/               Composition root and router
{% endif %}internal/config/               Configuration loading
{% if cookiecutter.include_orm == "y" %}internal/db/                   Connections, migrations, transactions
internal/model/                  Domain models (bun)
internal/service/                Business logic
internal/schema/                 Model-derived DDL generator
{% endif %}{% if cookiecutter.include_web == "y" %}internal/handler/              HTTP handlers (Huma)
internal/middleware/             Auth, CORS, metrics middleware
{% endif %}{% if cookiecutter.include_workers == "y" %}internal/worker/               Worker pool and Asynq tasks
{% endif %}{% if cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y" %}internal/cli/                  Cobra commands
{% endif %}internal/version/                Build-time version info
{% if cookiecutter.include_orm == "y" %}migrations/                      Embedded goose migrations
{% endif %}configs/                         YAML configuration files
{% if cookiecutter.include_frontend == "y" and cookiecutter.include_web == "y" %}frontend/                        SvelteKit SPA source
cmd/{{ cookiecutter.project_slug }}/dist/            Embedded SPA build output (gitignored except .keep)
{% endif %}test/                            Test suites (mirrors internal/)
docs/dev/                        Developer documentation
{% if cookiecutter.include_docker == "y" and (cookiecutter.include_web == "y" or cookiecutter.include_workers == "y" or cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y") %}scripts/                         Developer scripts
{% endif %}```

## Important Commands

```bash
just install       # Install dependencies and pinned tools
{% if cookiecutter.include_web == "y" %}just build         # Build binary with version info
just run           # Run the web server locally
just dev           # Hot reload (Air; also Vite when frontend enabled)
{% endif %}{% if cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y" %}just build-cli     # Build CLI binary
just run-cli       # Run the CLI tool
{% endif %}{% if cookiecutter.include_workers == "y" %}just run-workers   # Run the worker command
{% endif %}just test          # Cached race-enabled tests
just test-ci       # Uncached CI-equivalent tests
just test-coverage # Coverage report
just lint          # golangci-lint
just lint-check    # Lint new code only
just fmt           # gofmt
just fmt-check     # Verify formatting
just vet           # go vet
just chores        # fmt, lint, vet
just vuln-check    # govulncheck
{% if cookiecutter.include_orm == "y" %}just migrate-plan    # Migration status
just migrate-apply   # Apply pending migrations
just migrate-down    # Roll back the latest migration
just migrate-create add_widget  # Create paired dialect migrations
just schema-check    # Fresh migration vs model parity
{% endif %}{% if cookiecutter.include_web == "y" %}just openapi         # Regenerate OpenAPI document
just openapi-check   # Fail on OpenAPI drift
just update-snapshots
{% endif %}{% if cookiecutter.include_frontend == "y" and cookiecutter.include_web == "y" %}just frontend-build  # Build and embed the SPA
just test-component  # Vitest component tests
just lint-testids    # Test ID coverage
just test-e2e        # Playwright smoke test
{% endif %}{% if cookiecutter.include_docker == "y" and (cookiecutter.include_web == "y" or cookiecutter.include_workers == "y" or cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y") %}just docker-build    # Build runtime image target(s)
just docker-up       # Start dev Compose stack
just docker-down     # Stop dev Compose stack
{% endif %}```

## Best Practices

### Testing (Required)

**Every new feature MUST include passing tests before it is considered complete.**

- Cover happy paths, error cases, edge cases, and validation failures.
- Use table-driven tests with `t.Run()` and `require`/`assert`.
{% if cookiecutter.include_orm == "y" %}
- Use `test/util.NewTestEnv(t)` for isolated migrated test databases; do not create schema from models in tests.
- Never modify or delete applied migrations; keep PostgreSQL and SQLite migrations matched.
{% endif %}{% if cookiecutter.include_web == "y" %}
- Build test APIs with `handler.NewAPI` / `handler.Config()`; contract tests must cover secured routes and 422 validation.
- Update OpenAPI snapshots deliberately and review the diff.
{% endif %}
- Target 80%+ line coverage and run tests with `-race`.
- Test packages use the `_test` suffix (for example `package handler_test`).
- Avoid fixed sleeps and shared mutable state; wait for explicit readiness/acks.

### General

- Write idiomatic Go following the [Uber Go Style Guide](https://github.com/uber-go/guide) and Effective Go.
- Use `{{ cookiecutter.import_path }}` as the module import path.
- Place application code in `internal/`; entry points live in `cmd/`.
- Prefer composition over inheritance. Define interfaces where consumed, not where implemented.
- Do not use package-level mutable globals for database handles, loggers, or config.

### Error Handling

- Wrap errors with `%w` and context: `fmt.Errorf("operation: %w", err)`.
- Check sentinels with `errors.Is`; unwrap typed errors with `errors.As`.
- Join independent shutdown errors with `errors.Join`.
- Never swallow errors silently.
- Return RFC 9457 problem responses from Huma handlers; do not leak internal errors.

### Logging

- Use `log/slog` only; never `fmt.Println` for application logs.
- Pass loggers into constructors; use structured attributes.

### Configuration and Security

- Environment names use `APP_SECTION__FIELD`; preserve single underscores inside a segment.
- Authentication fails closed. Never disable auth outside development or commit real secrets.
- Validate all request input with Huma tags and explicit optional markers.
- Secrets come from environment values; distroless runtime images have no shell.

### Production Ready

- No stubs or dev-only branches in `internal/`; behavior differences are configuration.
- Run `just chores` and `just test-ci` before finishing.

## Files

- Filenames must be lowercase.
- Developer documentation lives in `docs/dev/`; update `docs/dev/README.md` when adding a doc.
{% if cookiecutter.include_orm == "y" %}- Database models live in `internal/model/`; schema parity is enforced by tests and scripts.
{% endif %}- Configuration lives in `internal/config/config.go` and `configs/config.yaml`.
- `.env` is gitignored; `.env.example` is the template.
- Use `git mv` for tracked file renames.
{% if cookiecutter.include_ai == "y" and cookiecutter.include_web == "y" %}
- Agent skills live in `.agents/skills/`; keep examples compiling against the current APIs and commands.
{% endif %}
