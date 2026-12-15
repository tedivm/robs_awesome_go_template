# Docker

The project uses multi-stage Docker builds with a distroless, non-root runtime.

## Build targets

| Target | Kind | Description |
|--------|------|-------------|
{% if cookiecutter.include_web == "y" %}| `web-build` | compile | Go build with embedded frontend (when enabled) |
| `web` | runtime | Distroless image with server binary and `static/` |
{% endif %}{% if cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y" %}| `cli-build` | compile | CLI build |
| `cli` | runtime | Distroless image with CLI binary |
{% endif %}{% if cookiecutter.include_workers == "y" %}| `worker-build` | compile | Worker build |
| `worker` | runtime | Distroless image with worker binary |
{% endif %}| `dev` | development | Go toolchain image used by Compose dev |

`docker build --target web` (or `cli`/`worker`) produces the runtime image; do not target the compile stages. `docker build .` uses the final runtime stage.

```bash
just docker-build
{% if cookiecutter.include_web == "y" %}just docker-build-web
{% endif %}{% if cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y" %}just docker-build-cli
{% endif %}{% if cookiecutter.include_workers == "y" %}just docker-build-worker
{% endif %}```

Runtime images use `gcr.io/distroless/static-debian12:nonroot`. There is no shell; pass configuration through environment variables and mounted files.

## Development stack

`docker-compose.yaml` builds the `dev` target and bind-mounts the repository to `/src`. It includes PostgreSQL when ORM is enabled and Redis when workers are enabled. The app service is included when web or workers are enabled.

- `scripts/dev.sh` applies migrations and starts Air (web) or the worker. Air watches Go files.
{% if cookiecutter.include_frontend == "y" and cookiecutter.include_web == "y" %}
- Build the embedded SPA locally with `just frontend-build`, or run `just dev` to start Air and Vite together.
{% elif cookiecutter.include_web == "y" %}
- Run `just dev` locally to start the Go server with Air.
{% endif %}
- The dev environment explicitly sets `APP_AUTH__AUTH_METHOD=none`, which config validation permits only in development.
- Compose relies on the database healthcheck instead of running `pg_isready` inside the Go image.
- `just docker-up` builds and starts the dev stack; `just docker-down` stops it.

## Production stack

{% if cookiecutter.include_web == "y" or cookiecutter.include_workers == "y" %}
`docker-compose.prod.yaml` uses runtime targets (`web`/`worker`). Production requires non-default secrets and a non-default web port:

```bash
cp .env.example .env
# replace APP_AUTH__JWT_SECRET, APP_AUTH__API_KEY, and DB_PASSWORD
just docker-up-prod
```

- The web service runs on port `9090`, mounts `configs/config.yaml` read-only, and sets `CONFIG_PATH=/app/configs/config.yaml`.
- Startup validation rejects the development placeholder secrets, `auth_method=none`, and the default port in production.
- Migrations are applied automatically at startup using embedded migrations with a PostgreSQL advisory lock and timeout.
- Both `APP_AUTH__JWT_SECRET` and `DB_PASSWORD` are required via Compose `${VAR:?}` interpolation.
{% else %}
Production Compose is not generated for this feature combination (no web or worker service).
{% endif %}
