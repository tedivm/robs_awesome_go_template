# Configuration

Configuration is loaded with [Koanf](https://github.com/knadh/koanf). Precedence from lowest to highest:

1. Defaults applied in `internal/config/config.go`
2. YAML file (`configs/config.yaml`, or the path in `CONFIG_PATH`)
3. Environment variables loaded from `.env` (if present) and the process environment

If `CONFIG_PATH` is set explicitly and the file does not exist, startup fails. A missing default `configs/config.yaml` is allowed and defaults are used.

## Environment variable naming

All environment variables use the `APP_` prefix.

- A name containing `__` is split into path segments. Single underscores inside a segment are preserved.
  `APP_AUTH__JWT_SECRET` → `auth.jwt_secret`
  `APP_SERVER__REQUEST_TIMEOUT` → `server.request_timeout`
- A name with no `__` keeps the legacy behavior: every underscore becomes a dot.
  `APP_DATABASE_DSN` → `database.dsn`

Prefer the double-underscore form for multi-word fields. See `.env.example` for a starting point.

## Configuration reference

{% if cookiecutter.include_web == "y" %}
### Server

| Key | Env example | Default | Notes |
|-----|-------------|---------|-------|
| `server.port` | `APP_SERVER__PORT` | `8080` | Listener port |
| `server.environment` | `APP_SERVER__ENVIRONMENT` | `development` | `production` enables strict validation |
| `server.read_timeout` | `APP_SERVER__READ_TIMEOUT` | `30` | Seconds |
| `server.write_timeout` | `APP_SERVER__WRITE_TIMEOUT` | `30` | Seconds |
| `server.request_timeout` | `APP_SERVER__REQUEST_TIMEOUT` | `30` | Per-request context deadline, seconds |
| `server.rate_limit` | `APP_SERVER__RATE_LIMIT` | `100` | Concurrent in-flight request cap; must be at least 1 |

### Authentication and CORS

| Key | Env example | Default | Notes |
|-----|-------------|---------|-------|
| `auth.auth_method` | `APP_AUTH__AUTH_METHOD` | `api_key` | `api_key` or `none` (development only) |
| `auth.jwt_secret` | `APP_AUTH__JWT_SECRET` | empty (dev default in config file) | Required for `api_key` |
| `auth.api_key` | `APP_AUTH__API_KEY` | empty (dev default in config file) | Required for `api_key` |
| `cors.allowed_origins` | `APP_CORS__ALLOWED_ORIGINS` | `[]` | Empty means no cross-origin requests |
| `cors.allowed_methods` | `APP_CORS__ALLOWED_METHODS` | GET, POST, PUT, PATCH, DELETE, OPTIONS | |
| `cors.allowed_headers` | `APP_CORS__ALLOWED_HEADERS` | Content-Type, Authorization | |
{% endif %}{% if cookiecutter.include_orm == "y" %}
### Database

| Key | Env example | Default | Notes |
|-----|-------------|---------|-------|
| `database.driver` | `APP_DATABASE__DRIVER` | `sqlite` | `sqlite` or `postgres` |
| `database.dsn` | `APP_DATABASE__DSN` | `app.db` | SQLite path or PostgreSQL URL/key-value DSN |
| `database.max_open_conns` | `APP_DATABASE__MAX_OPEN_CONNS` | `25` | |
| `database.max_idle_conns` | `APP_DATABASE__MAX_IDLE_CONNS` | `5` | |
| `database.conn_max_lifetime` | `APP_DATABASE__CONN_MAX_LIFETIME` | `3600` | Seconds |
| `database.migration_timeout` | `APP_DATABASE__MIGRATION_TIMEOUT` | `300` | Seconds; applied at startup and by migration commands |
{% endif %}{% if cookiecutter.include_workers == "y" %}
### Redis

| Key | Env example | Default | Notes |
|-----|-------------|---------|-------|
| `redis.addr` | `APP_REDIS__ADDR` | `localhost:6379` | Empty disables the in-process worker server |
| `redis.password` | `APP_REDIS__PASSWORD` | empty | |
| `redis.db` | `APP_REDIS__DB` | `0` | |
{% endif %}
### Logging

| Key | Env example | Default | Notes |
|-----|-------------|---------|-------|
| `log.level` | `APP_LOG__LEVEL` | `info` (file sets `debug`) | `debug`, `info`, `warn`, `error`, `trace` |
| `log.format` | `APP_LOG__FORMAT` | `json` | `json` or `text` |

## Validation

`config.Validate()` rejects invalid ranges, unsupported drivers, missing database DSNs, invalid log settings, and invalid auth configuration. `ValidateForProduction()` additionally:

{% if cookiecutter.include_orm == "y" %}- rejects the implicit `app.db` SQLite path unless set explicitly;
{% endif %}- rejects unknown auth modes or `auth_method=none`;
- rejects the development placeholder JWT secret and API key;
{% if cookiecutter.include_web == "y" %}- rejects the default port `8080` when `server.environment=production`.
{% endif %}
{% if cookiecutter.include_web == "y" %}
Start the server with a real secret set in the environment:

```bash
APP_AUTH__JWT_SECRET="$(openssl rand -hex 32)" \
APP_AUTH__API_KEY="$(openssl rand -hex 32)" \
just run
```
{% endif %}
