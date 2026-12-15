# Testing

Run Go tests with:

```bash
just test           # cached race-enabled suite (local loop)
just test-ci        # -count=1, CI-equivalent
just test-verbose
just test-coverage
```

`test/` mirrors `internal/`. Use table-driven tests with `t.Run()`, `require` for setup assertions, and `assert` for checks.

## Isolated databases

{% if cookiecutter.include_orm == "y" %}
Database tests use `test/util.NewTestEnv(t)`. Each test gets its own migrated database:

- SQLite: a copy of a per-package migrated template file in `t.TempDir()`.
- PostgreSQL: a unique database cloned from a per-package migrated template database and dropped after the pool closes.

Do not create tables from bun models in tests; apply the embedded goose migrations so schema parity and constraints are exercised. Each test gets an isolated database, so parallel packages and subtests do not drop each other's tables. Package tests use a semaphore to stay within the connection budget.

{% if cookiecutter.include_docker == "y" and (cookiecutter.include_web == "y" or cookiecutter.include_workers == "y" or cookiecutter.include_cli == "y") %}
Run PostgreSQL tests against a dedicated stack on port 5433:

```bash
just test-postgres
just pg-test-clean
```

The script starts `docker-compose.pgtest.yaml`, waits for readiness, runs all tests with `-p 4`, and tears down the dedicated project. CI uses a PostgreSQL 17 service and URL DSN (`postgres://...`).
{% else %}
PostgreSQL test runs require a URL DSN in `APP_DATABASE__DSN` and `APP_DATABASE__DRIVER=postgres`; create a disposable database with permission to `CREATEDB`.
{% endif %}
{% else %}
This generated project does not include the ORM/database layer.
{% endif %}

## Handler and API tests

{% if cookiecutter.include_web == "y" %}
Build APIs with `handler.NewAPI` so tests use the production `handler.Config()` (`FieldsOptionalByDefault = false`). `humatest.New(t, handler.Config())` returns `(http.Handler, TestAPI)` and provides `Get`/`Post`/`Do` helpers.

`test/handler/openapi_test.go` pins the OpenAPI document against `docs/openapi.json`. `test/handler/contract_test.go` walks secured operations to require authentication and pins 422 validation. Update snapshots deliberately:

```bash
just update-snapshots
```
{% else %}
This generated project does not include the HTTP API layer.
{% endif %}

## Test design

- Prefer table-driven cases for validation and error paths.
- Test the happy path, invalid input, not-found, and unexpected errors.
- Avoid fixed sleeps and arbitrary deadlines in concurrency tests; wait for readiness/acknowledgements or poll with a bounded timeout.
- Keep tests deterministic and independent; never rely on execution order.
- Use `t.TempDir()` and `t.Setenv()`/`t.Chdir()` for filesystem and environment isolation.

{% if cookiecutter.include_web == "y" and cookiecutter.include_frontend == "y" %}
## Frontend tests

```bash
just test-component   # Vitest components
just lint-testids     # static test ID check
just test-e2e         # Playwright smoke test against Vite
```

See [frontend.md](frontend.md).
{% endif %}
