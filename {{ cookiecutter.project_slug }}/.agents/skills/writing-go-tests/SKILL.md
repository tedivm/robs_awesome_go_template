---
name: writing-go-tests
description: Write Go unit, service, handler, contract, and database tests following project conventions.
license: MIT
compatibility: Requires Go {{ cookiecutter.go_version }} and testify.
---

# Writing Go Tests

Every feature change needs tests for the happy path, validation/errors, and edge
cases.

## Conventions

- Use table-driven tests with `t.Run()` subtests.
- Use `require` for setup assertions and `assert` for checks.
- Test packages use the `_test` suffix (for example `package handler_test`).
- Keep tests isolated and parallel-safe; never rely on package globals or
  execution order.
- Use `t.TempDir()`, `t.Setenv()`, and `t.Chdir()` for isolation.
- Avoid fixed sleeps; wait for explicit readiness or acknowledgements with a
  bounded timeout.

```bash
just test
just test-ci
just test-verbose
just test-coverage
```

`just test` uses cached results locally; `just test-ci` forces `-count=1` for a
CI-equivalent run.

## Database tests

{% if cookiecutter.include_orm == "y" %}
Use `test/util.NewTestEnv(t)` to obtain an isolated database migrated with the
embedded goose chain. SQLite tests copy a per-package migrated template file;
PostgreSQL tests clone a unique database per test and drop it after the pool
closes.

- Do not use `:memory:` SQLite with multiple pooled connections; each connection
  would see a separate database. Use the test env helper instead.
- Do not create tables from bun models in tests; apply real migrations so
  constraints and indexes match production.
- Each test has its own database, so packages can run in parallel. Use `-p 4`
  and the package semaphore stays within the connection budget.
{% if cookiecutter.include_docker == "y" and (cookiecutter.include_web == "y" or cookiecutter.include_workers == "y" or cookiecutter.include_cli == "y") %}
- `just test-postgres` starts an isolated PostgreSQL stack on port 5433 and
  runs the full test tree with a URL DSN.
{% endif %}
{% else %}
This project does not include the database layer; no database fixtures are
needed.
{% endif %}

## Handler tests

{% if cookiecutter.include_web == "y" %}
Use the production Huma configuration from `handler.Config()`; never build tests
with a different default config. `humatest.New(t, handler.Config())` returns
`(http.Handler, humatest.TestAPI)` and provides request helpers. Alternatively
build `handler.NewAPI(router, server, "Test")`.

Cover:
- successful responses and payload shape;
- validation failures returning 422 problem JSON;
- missing resources returning 404;
- missing/invalid auth returning 401 problem JSON;
- contract tests walking secured OpenAPI operations.
{% else %}
This project does not include the HTTP handler layer.
{% endif %}

## ASCII/error behavior

- Check response bodies and status codes; assert problem documents include
  `status` and `detail`/`title`.
- Assert errors with `errors.Is`/`assert.ErrorIs` when services return
  sentinels.
- Log output should not leak secrets or internal error details.
