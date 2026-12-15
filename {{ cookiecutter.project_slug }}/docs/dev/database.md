# Database

The database layer uses [bun](https://github.com/uptrace/bun) over PostgreSQL (production) or SQLite (local and default tests). `internal/db` owns connections, SQLite pragmas, migrations, transactions, and error classification.

## Connections

`db.Open(cfg)` opens the configured driver, applies pool settings, and pings with a timeout. SQLite DSNs automatically receive pragmas for a busy timeout, immediate transactions, and—for file databases—WAL mode and `synchronous=NORMAL`. This avoids `SQLITE_BUSY` failures under concurrent writes.

## Models

Models live in `internal/model` and embed `BaseModel`. Use comma-separated bun tags and embed `bun.BaseModel` with a table tag:

```go
type Item struct {
    BaseModel `bun:"table:items,alias:i"`

    Name        string     `bun:"type:varchar(255),notnull" json:"name"`
    Description string     `bun:"type:text" json:"description"`
    CreatedBy   *uuid.UUID `bun:"type:uuid" json:"created_by,omitempty"`
}
```

`BaseModel.BeforeAppendModel(ctx, query bun.Query)` populates a UUID on insert and updates timestamps. It implements bun's per-row hook; the older `BeforeInsert(ctx)` signature without the query argument is not invoked by bun v1.3.

Bun tag and query notes:

- Ignore a field with ``bun:"-"``; scan-only fields use `scanonly`.
- Relations use `join:base_column=join_column` (for example `bun:"rel:has-many,join:id=category_id"`).
- `Count(ctx)` returns `(int64, error)`.
- Partial unique indexes and CHECK constraints belong in migrations; they cannot be inferred from bun tags.
- Partial indexes are declared in schema/migration tooling, not struct tags.

## Transactions and errors

Use `db.Tx(ctx, fn)` to commit on success and roll back on error or panic:

```go
err := database.Tx(ctx, func(ctx context.Context, tx bun.Tx) error {
    _, err := tx.NewInsert().Model(item).Exec(ctx)
    return err
})
```

Use `db.IsNotFound(err)` and `db.IsUniqueViolation(err)` for dialect-independent checks instead of matching raw database error strings repeatedly.

## Testing

`test/util.NewTestEnv(t)` creates an isolated migrated database per test:

- SQLite: a file copy of a migrated per-package template database.
- PostgreSQL: a unique database cloned from a migrated per-package template database, dropped after the test.

Tests apply real goose migrations, not model DDL, so schema drift is visible. See [migrations.md](migrations.md) and [testing.md](testing.md).
