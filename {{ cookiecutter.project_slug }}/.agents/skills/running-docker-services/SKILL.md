---
name: running-docker-services
description: Build and run the Docker development/production stacks and runtime targets.
license: MIT
compatibility: Requires Docker and Docker Compose when generated.
---

# Running Docker Services

The project uses multi-stage builds with `gcr.io/distroless/static-debian12:nonroot`
runtime images. Do not target compile stages (`web-build`, `cli-build`,
`worker-build`) when you want a runtime image.

## Targets

{% if cookiecutter.include_web == "y" %}- `web` — runtime image with server binary and `static/`
{% endif %}{% if cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y" %}- `cli` — runtime image with CLI binary
{% endif %}{% if cookiecutter.include_workers == "y" %}- `worker` — runtime image with worker binary
{% endif %}- `dev` — Go toolchain image used by `docker-compose.yaml`

```bash
just docker-build
{% if cookiecutter.include_web == "y" %}just docker-build-web
{% endif %}{% if cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y" %}just docker-build-cli
{% endif %}{% if cookiecutter.include_workers == "y" %}just docker-build-worker
{% endif %}just docker-up
just docker-down
```

## Development stack

`docker-compose.yaml` builds `target: dev` and binds the repository to `/src`.
It starts the services enabled for your features: PostgreSQL for ORM, Redis for
workers, and an app service when web or workers are enabled. The app service
sets `APP_AUTH__AUTH_METHOD=none` (development-only) and applies migrations via
`scripts/dev.sh`.{% if cookiecutter.include_web == "y" %} Air provides Go hot reload for the web server.{% endif %}{% if cookiecutter.include_frontend == "y" and cookiecutter.include_web == "y" %}
Run Vite on the host with `just frontend-dev`, or run Air and Vite together with `just dev`.{% elif cookiecutter.include_web == "y" %}
Run the Go server with Air using `just dev`.{% endif %}

## Production stack

{% if cookiecutter.include_web == "y" or cookiecutter.include_workers == "y" %}
`docker-compose.prod.yaml` uses runtime targets, a read-only config mount with
`CONFIG_PATH`, port `9090` for web, and required secrets via Compose
interpolation (`APP_AUTH__JWT_SECRET`, `APP_AUTH__API_KEY`, `DB_PASSWORD`).
Copy `.env.example` to `.env` and replace the placeholder values before running:

```bash
just docker-up-prod
```

Startup validation rejects development credentials, `auth_method=none`, and
the default port in production. Distroless images have no shell; pass secrets
as environment values, not file paths.
{% else %}
Production Compose is not generated when there is no web or worker service.
{% endif %}

## Troubleshooting

- Image looks like the Go compiler image with source: you targeted a compile
  stage; use `web`, `cli`, or `worker`.
- Startup exits with invalid config: check required auth secrets and port in
  production.
- Bind mount permissions or stale node modules: remove the frontend named
  volumes for the dev stack and retry.
