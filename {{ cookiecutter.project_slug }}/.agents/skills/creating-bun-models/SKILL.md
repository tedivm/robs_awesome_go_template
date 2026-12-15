---
name: creating-bun-models
description: Create and modify bun models, tags, relations, hooks, queries, and migration pairing.
license: MIT
compatibility: Requires Go {{ cookiecutter.go_version }} and bun v1.3.
---

# Creating bun Models

Models live in `internal/model/` and embed `BaseModel`.

## Model shape

```go
type Widget struct {
    BaseModel `bun:"table:widgets,alias:w"`

    Name        string         `bun:"type:varchar(255),notnull"`
    Description string         `bun:"type:text"`
    CategoryID  *uuid.UUID     `bun:"type:uuid"`
    Category    *Category      `bun:"rel:belongs-to,join:category_id=id"`
    Tags        []Tag          `bun:"rel:many-to-many,join:id=widget_id"`
}
```

Bun v1.3 details to remember:

- Tags are comma-separated: `bun:"type:text,notnull"`; defaults are
  `bun:"type:bool,default:false"`.
- Ignore a field with ``bun:"-"``; scan-only fields use `scanonly`.
- Relations use `join:base_column=join_column`; `on:` is not valid.
- There is no generic bun slice wrapper type; use `[]T`.
- `Count(ctx)` returns `(int64, error)`.
- `Limit` and `Offset` accept int64.
- Partial indexes and CHECK constraints cannot be expressed in struct tags; add
  them in migrations/schema overlays and keep parity.
- Soft deletes use `deleted_at` with the `soft_delete` tag; queries filter
  automatically.

## Hooks

`BaseModel` implements bun's per-row hook:

```go
func (b *BaseModel) BeforeAppendModel(ctx context.Context, query bun.Query) error
```

It assigns a UUID on insert and updates timestamps before insert/update. A bare
`BeforeInsert(ctx)` method without the query argument does not match bun's
interface and is never called.

## Queries and transactions

Use the injected `s.db` handle in services; never package globals.

```go
item := &model.Widget{}
err := s.db.NewSelect().Model(item).Where("id = ?", id).Scan(ctx)
if err != nil {
    if db.IsNotFound(err) {
        return WidgetRead{}, ErrNotFound
    }
    return WidgetRead{}, err
}

total, err := s.db.NewSelect().Model(&items).Count(ctx)
```

Use `database.Tx(ctx, func(ctx context.Context, tx bun.Tx) error { ... })` for
multi-step changes and `db.IsUniqueViolation(err)` for conflicts.

## Creating tables

Do not create tables from models in tests. Update the model, add paired
migrations, and let tests apply the embedded goose chain:

```bash
just migrate-create add_widgets
just schema-check
just test
```

`migrations/pg` and `migrations/sqlite` must share version numbers and
descriptions. Never edit an applied migration.
