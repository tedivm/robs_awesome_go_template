# Security

## Authentication

{% if cookiecutter.include_web == "y" %}
Authentication is implemented in `internal/middleware/auth.go` and `internal/service/auth.go`. It fails closed:

- `auth_method: api_key` (default) requires both `auth.jwt_secret` and `auth.api_key`; startup validation rejects missing values.
- `auth_method: none` is permitted only when `server.environment` is `development`. Production validation rejects it and rejects the development placeholder secrets shipped in `configs/config.yaml`.
- The auth middleware rejects all non-public requests when the JWT secret is empty unless `Disabled` is explicitly set.
- Public paths are matched exactly or by slash boundary: `/health`, `/metrics`, `/static/`, `/openapi.json`, `/openapi.yaml`, `/docs`, `/schemas/`, and `/api/v1/auth/login`.
- Authentication errors return RFC 9457 problem documents (`application/problem+json`) and a `WWW-Authenticate: Bearer` header.

### Getting a token

```bash
curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"api_key":"dev-api-key-change-me"}'
```

Use the returned token:

```bash
curl -H "Authorization: Bearer <token>" http://localhost:8080/api/v1/items
```

{% if cookiecutter.include_frontend == "y" %}
The embedded SPA is served publicly; auth middleware protects only `/api/` and the health/metrics/docs endpoints remain public. Do not put secrets in client-side code.
{% endif %}
## Secrets

- Never commit `.env` or real credentials. Use environment variables or your orchestrator's secret injection.
- The runtime images are distroless and contain no shell; this application reads secrets from environment values, not `_FILE` path variables.
- Production Compose requires `APP_AUTH__JWT_SECRET`, `APP_AUTH__API_KEY`, and `DB_PASSWORD` at startup via `${VAR:?}` interpolation.
- Rotate JWT secrets by restarting with the new value; existing tokens are invalidated.
{% else %}
This project does not include the web server or authentication middleware. Keep credentials in environment variables and never commit secrets.
{% endif %}

## Headers and CORS

{% if cookiecutter.include_web == "y" %}
`internal/app/router.go` sets `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, and a Content-Security-Policy. The default non-frontend CSP is `default-src 'self'`. Frontend builds allow WebSocket connections and inline SvelteKit hydration styles/scripts; review that policy when adding third-party resources.

CORS defaults to an empty origin allowlist (no cross-origin requests). Configure origins explicitly through `cors.allowed_origins`; the middleware sets `Vary: Origin` and only returns preflight success for allowed origins and methods.
{% endif %}

## Input validation

{% if cookiecutter.include_web == "y" %}
All request input is validated through Huma struct tags. `FieldsOptionalByDefault` is `false` in `handler.Config()`; mark optional fields with `required:"false"` (or `omitempty`) rather than relying on zero values. Validation failures return 422 problem responses.

## Containers

{% if cookiecutter.include_docker == "y" and (cookiecutter.include_web == "y" or cookiecutter.include_workers == "y" or cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y") %}
The runtime images use `gcr.io/distroless/static-debian12:nonroot` and run as a non-root user. Build targets are named `web`, `cli`, and `worker` according to enabled features. Scan images with Trivy in the Security workflow and run `just vuln-check` for Go vulnerabilities.
{% endif %}
{% endif %}
{% if cookiecutter.include_orm == "y" %}
## Database security

- Use parameterized bun queries; never interpolate untrusted input into SQL.
- SQLite connections enable a busy timeout, immediate transactions, and WAL for file databases.
- PostgreSQL migrations acquire a session advisory lock and run under a timeout.
- Soft-deleted rows remain in the database; use the transaction helper in `internal/db` for multi-step writes.
{% endif %}
