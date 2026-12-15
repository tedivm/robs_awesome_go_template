# API

The HTTP API uses [Chi](https://github.com/go-chi/chi) for routing and [Huma v2](https://github.com/danielgtaylor/huma) for OpenAPI-first typed handlers.

## Shared configuration

`internal/handler/server.go` defines `handler.Config(title)`, used by the server, tests, and the OpenAPI generator:

- `FieldsOptionalByDefault = false` — fields are required unless explicitly marked optional with `required:"false"`, `omitempty`, or `omitzero`.
- A `bearer` HTTP security scheme is declared so protected operations appear in the OpenAPI document.

Define operations with `huma.Register` and the `operation(...)` helper in `internal/handler/errors.go` so every route has an `OperationID`, `Summary`, `Tags`, `DefaultStatus`, and (for protected routes) `Security`.

## Routes

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| `POST` | `/api/v1/auth/login` | Public | Exchange API key for JWT |
| `GET` | `/api/v1/items` | Bearer | List items (`limit`, `offset`) |
| `POST` | `/api/v1/items` | Bearer | Create item |
| `GET` | `/api/v1/items/{id}` | Bearer | Get item |
| `PUT` | `/api/v1/items/{id}` | Bearer | Update item |
| `DELETE` | `/api/v1/items/{id}` | Bearer | Soft-delete item |
| `GET` | `/health` | Public | Health/readiness check (503 if DB unavailable) |
| `GET` | `/metrics` | Public | Prometheus metrics |
{% if cookiecutter.include_frontend == "y" %}
| `GET` | `/_app/*`, `/assets/*` | Public | Embedded SPA assets |
{% endif %}

## Status codes and errors

- `200` for reads/actions, `201` for creates, `204` for deletes.
- Validation failures are `422 Unprocessable Entity`.
- Missing resources are `404`; authentication failures are `401`.
- Errors use RFC 9457 problem documents (`application/problem+json`) via Huma and `middleware.writeProblem`.
- Unknown `/api/*` paths return a JSON problem 404 rather than plain text.

Services return sentinel errors (`ErrNotFound`, `ErrInvalid`, `ErrInvalidAPIKey`); `Server.httpErr` maps them to HTTP responses and logs unexpected errors without leaking internals.

## OpenAPI and docs

Huma serves interactive docs at `/docs` (Stoplight Elements), `/openapi.json`, `/openapi.yaml`, and `/schemas/` using OpenAPI 3.1.

```bash
just openapi        # regenerate docs/openapi.json (+ frontend types if enabled)
just openapi-check  # fail on drift; calls go/npm directly
just update-snapshots
```

`test/handler/openapi_test.go` compares the generated document with `docs/openapi.json`; `test/handler/contract_test.go` walks secured operations to require auth and pins 422 validation. Update snapshots intentionally and review the diff.

## Pagination

List endpoints accept `limit` (1–100, default 20) and `offset` (default 0) and return `{items, total, limit, offset}`.
