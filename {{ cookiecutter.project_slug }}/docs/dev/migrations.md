# Migrations

SQL migrations use [goose](https://github.com/pressly/goose) and are embedded in the binary from `migrations/pg` and `migrations/sqlite` by `migrations/embed.go`.

## Rules

- **Migrations are append-only.** Never edit or delete a migration that has been applied or merged; add a new migration instead. CI runs `scripts/check-migrations-immutable.sh` on pull requests.
- Keep PostgreSQL and SQLite chains in lockstep: both directories must have identical sequential version numbers and descriptions.
- Use zero-padded sequential filenames (`00001_baseline.sql`). `just migrate-create <snake_case_name>` creates matching drafts in both directories and refreshes `atlas.sum`.
- Do not regenerate an applied baseline. `scripts/generate-schema.sh` is a one-time baseline generator for a project freeze.

## Running migrations

Migrations run automatically during startup via `internal/db` using the embedded filesystem, a PostgreSQL session advisory lock, and `database.migration_timeout`. The same provider is used by the standalone command and (when enabled) the CLI:

```bash
just migrate-plan      # status
just migrate-apply     # apply all pending
just migrate-down      # roll back the most recent migration
just migrate-create add_widget
```

The standalone command is `go run ./cmd/migrate` (`--status`, `--down`). It works from any working directory and inside distroless images.

## Writing SQL

Each file uses goose annotations:

```sql
-- +goose Up
CREATE TABLE IF NOT EXISTS widgets (
  id UUID NOT NULL PRIMARY KEY,
  name VARCHAR(255) NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS widgets;
```

- goose wraps each migration in a transaction by default. Add `-- +goose NO TRANSACTION` for statements that cannot run in a transaction.
- `-- +goose StatementBegin` / `-- +goose StatementEnd` are parser directives for statements containing semicolons (functions, triggers, large blocks), not transaction toggles.
- Environment substitution requires `-- +goose ENVSUB ON`; it is disabled by default.
- PostgreSQL uses native UUID/TIMESTAMPTZ and `gen_random_uuid()`; SQLite uses text-compatible types and `current_timestamp`/`strftime`. Keep both dialect files compatible with the shared bun model.

## Schema parity

The baseline is generated from bun models through `internal/schema` and `tools/schema-loader` (Atlas Bun provider). `atlas.hcl` configures Atlas environments.

```bash
just schema-freeze   # regenerate baseline from models (pre-freeze only)
just schema-check    # fresh goose migration vs model schema (SQLite; Postgres if SCHEMA_DB_URL is set)
just schema-diff     # SQLite parity check
just migrate-validate
```

`schema-check` and `migrate-create` require the Atlas CLI v1.4.0 and goose CLI on `PATH`; `schema-freeze` uses `go run`. CI installs pinned schema tools and runs schema drift plus immutability checks. Test chains are verified for dialect parity in `test/util/migrations_test.go`.

Review generated migration drafts: check the Down block, transaction annotations, dialect-specific statements, and data safety before committing.
