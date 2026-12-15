---
name: adding-new-entities
description: Add a complete domain entity: bun model, migration, service, Huma handlers, and tests.
license: MIT
compatibility: Requires Go {{ cookiecutter.go_version }}, bun, goose, and Huma v2.
---

# Adding New Entities

Follow the existing `Item` slice across model, migration, service, handler, and
tests. Do not skip layers.

## Workflow

1. **Model** — add `internal/model/<entity>.go` embedding `model.BaseModel`:

   ```go
   package model

   type Widget struct {
       BaseModel `bun:"table:widgets,alias:w"`
       Name      string `bun:"type:varchar(255),notnull" json:"name"`
       Notes     string `bun:"type:text" json:"notes"`
   }
   ```

   Use comma-separated bun tags (`notnull`, not `not null`). Do not use `bson`
   tags. Add `Widget` to `Models()` in `internal/schema/schema.go`.

2. **Migration** — create paired dialect files:

   ```bash
   just migrate-create add_widgets
   ```

   Review the Atlas draft in `migrations/pg` and `migrations/sqlite`. PostgreSQL
   uses native UUID/TIMESTAMPTZ; SQLite uses text-compatible types and
   `current_timestamp`. Keep the Up/Down blocks and filenames matched.

3. **Service** — add `internal/service/<entity>.go` with a struct that holds
   `db *bun.DB`, a constructor, and methods taking `context.Context`:

   ```go
   type WidgetService struct{ db *bun.DB }

   func NewWidgetService(database *bun.DB) *WidgetService {
       return &WidgetService{db: database}
   }

   func (s *WidgetService) GetWidget(ctx context.Context, id uuid.UUID) (WidgetRead, error) {
       widget := &model.Widget{}
       if err := s.db.NewSelect().Model(widget).Where("id = ?", id).Scan(ctx); err != nil {
           if db.IsNotFound(err) {
               return WidgetRead{}, ErrNotFound
           }
           return WidgetRead{}, err
       }
       return toWidgetRead(*widget), nil
   }
   ```

   Construct it in `service.NewServices` and expose it as a field on
   `service.Services`. Use `db.Tx` for multi-step writes and `errors.Is` with
   sentinels.

4. **Handler** — add `registerWidgets(api)` as a method on `handler.Server`,
   called from `Server.Register`. Use `huma.Register` with `operation(...)`
   metadata and `s.httpErr(err)`. Mark optional fields `required:"false"`.

5. **Tests** — add service tests (`test/service/`) using
   `util.NewTestEnv(t).Services`, handler tests (`test/handler/`) using
   `handler.NewAPI`, and contract expectations. Regenerate OpenAPI:

   ```bash
   just openapi
   just test
   ```

## Common failures

- Migration version/description mismatch between dialects: fix before commit.
- Missing `required:"false"` tags on optional fields: requests get 422.
- Using package globals in services: dependencies must come from `Services` so
  tests remain isolated and parallel-safe.
- Returning raw database errors from handlers: map sentinels through
  `httpErr` and log unexpected errors.
