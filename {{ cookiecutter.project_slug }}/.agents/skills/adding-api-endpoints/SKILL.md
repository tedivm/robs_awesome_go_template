---
name: adding-api-endpoints
description: Add or modify Huma HTTP endpoints, request validation, OpenAPI metadata, and handler tests in this project.
license: MIT
compatibility: Requires Go {{ cookiecutter.go_version }} and Huma v2.
---

# Adding API Endpoints

Use this when adding routes, changing request/response schemas, or updating API
contracts.

## Checklist

1. Read `internal/handler/server.go`, `errors.go`, and an existing handler.
2. Define input/output structs with Huma tags. `FieldsOptionalByDefault` is
   `false` in `handler.Config()`: fields are required unless marked
   `required:"false"` (or `omitempty`/`omitzero`).
3. Register routes with `huma.Register(api, operation(...), handler)`.
   Provide `OperationID`, `Summary`, `Tags`, `DefaultStatus`, and set
   `Security` for authenticated operations via the helper.
4. Return domain results/errors from the service; use `s.httpErr(err)` to map
   sentinels (`ErrNotFound`, `ErrInvalid`, `ErrInvalidAPIKey`) to problem JSON
   responses. Unknown errors are logged and return 500.
5. Add tests in `test/handler/` using the production config:
   `handler.NewAPI(router, server, "Test")` or
   `humatest.New(t, handler.Config())`.
6. Regenerate and review the OpenAPI contract.

```go
router := chi.NewRouter()
server := handler.NewServer(logger, env.Services)
api := handler.NewAPI(router, server, "Test")
```

`humatest.New(tb, configs...)` returns `(http.Handler, humatest.TestAPI)`, not
an error. `TestAPI` embeds `huma.API` and provides request helpers.

## Validation and errors

- Use struct tags: `required:"true"`, `required:"false"`, `maxLength`, `minimum`,
  `maximum`, `pattern`, `enum`. Do not use pointer query parameters; use value
  query fields with defaults and empty-string checks.
- Validation failures are 422 responses produced by Huma. Service-level
  `ErrInvalid` maps to 422; missing resources map to 404 problem responses.
- To disable Huma's `$schema`/Link hooks in a custom config set
  `config.CreateHooks = nil`; do not rely on `TypeSchemaGetter` snippets from
  older versions.

## OpenAPI workflow

```bash
just openapi
just openapi-check
just update-snapshots
```

`test/handler/openapi_test.go` pins `docs/openapi.json` and
`test/handler/contract_test.go` checks auth and validation. Review snapshot
diffs; do not edit generated JSON by hand.

## Common failures

- Adding a route with no `OperationID` or duplicate ID: Huma rejects or
  overwrites; give each operation a unique ID.
- Forgetting `required:"false"` on an optional body field: validation returns
  422 when the client omits it.
- Returning raw `http.Error` text: clients expect RFC 9457 problem JSON.
