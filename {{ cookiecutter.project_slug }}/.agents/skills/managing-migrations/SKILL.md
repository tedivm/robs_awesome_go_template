---
name: managing-migrations
description: Create, apply, roll back, and validate embedded goose migrations and schema parity.
license: MIT
compatibility: Requires Go {{ cookiecutter.go_version }}, goose v3, and Atlas for draft generation.
---

# Managing Migrations

Migrations are embedded from `migrations/pg` and `migrations/sqlite` through
`migrations/embed.go` and applied with a locked, timed goose provider.

## Rules

- **Never edit or delete an applied migration.** Add a new migration instead;
  CI enforces immutability.
- Keep both dialect directories on the same sequential version and description.
- Use zero-padded filenames (`00002_add_widgets.sql`); do not leave timestamped
  drafts behind.
- Test schema changes by applying the real migration chain, not model DDL.

## Commands

```bash
just migrate-plan      # status
just migrate-apply     # apply pending
just migrate-down      # roll back the latest migration
just migrate-create add_widgets
just schema-check
just schema-freeze
just migrate-validate
```

`migrate-create` and `schema-check` require the Atlas CLI and goose CLI on
`PATH`. You can also run the standalone command directly:

```bash
go run ./cmd/migrate --status
go run ./cmd/migrate
go run ./cmd/migrate --down
```

The application applies embedded migrations automatically at startup.

## Writing SQL

```sql
-- +goose Up
CREATE TABLE IF NOT EXISTS widgets (
  id UUID NOT NULL PRIMARY KEY,
  name VARCHAR(255) NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS widgets;
```

- goose wraps each migration in a transaction by default. Use
  `-- +goose NO TRANSACTION` for statements that cannot run in a transaction.
- `-- +goose StatementBegin` / `-- +goose StatementEnd` are parser directives
  for statements containing semicolons (functions, triggers, large blocks). They
  are not transaction toggles.
- Environment substitution requires `-- +goose ENVSUB ON` and is disabled by
  default.
- PostgreSQL uses native UUID/TIMESTAMPTZ and `gen_random_uuid()`; SQLite uses
  text-compatible types and `current_timestamp`.

## Review checklist

- Both dialect files have the same version/description and coherent Up/Down.
- Down statements reverse indexes, constraints, and tables safely.
- Backfills are explicit and safe for existing rows.
- `just test` and `just schema-check` pass.
