{% if cookiecutter.include_frontend == "y" and cookiecutter.include_web == "y" %}
# ---- Node.js frontend builder ----

FROM node:26.14-alpine AS frontend-build

WORKDIR /src

COPY frontend/package.json frontend/package-lock.json frontend/.npmrc ./
RUN npm ci

COPY frontend/ .
RUN npm run build

{% endif %}# ---- Go builder (shared) ----
FROM golang:{{ cookiecutter.go_version }} AS builder

WORKDIR /src

# Copy dependency definitions first for caching
COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
ARG COMMIT=unknown
ARG DATE=unknown

{% if cookiecutter.include_web == "y" or cookiecutter.include_workers == "y" %}
# ---- Development runtime (Go toolchain + watcher) ----
FROM golang:{{ cookiecutter.go_version }} AS dev

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download
{% if cookiecutter.include_web == "y" %}
RUN go install github.com/air-verse/air@v1.67.5
{% endif %}
CMD ["sh", "scripts/dev.sh"]

{% endif %}{% if cookiecutter.include_workers == "y" %}
# ---- Worker compile stage ----
FROM builder AS worker-build

ARG VERSION=dev
ARG COMMIT=unknown
ARG DATE=unknown

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w -X {{ cookiecutter.import_path }}/internal/version.Version=${VERSION} -X {{ cookiecutter.import_path }}/internal/version.Commit=${COMMIT} -X {{ cookiecutter.import_path }}/internal/version.Date=${DATE}" \
    -o /app/worker \
    ./cmd/worker

# ---- Worker runtime target ----
FROM gcr.io/distroless/static-debian12:nonroot AS worker

WORKDIR /app

COPY --from=worker-build /app/worker .

ENTRYPOINT ["./worker"]

{% endif %}{% if cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y" %}
# ---- CLI compile stage ----
FROM builder AS cli-build

ARG VERSION=dev
ARG COMMIT=unknown
ARG DATE=unknown

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w -X {{ cookiecutter.import_path }}/internal/version.Version=${VERSION} -X {{ cookiecutter.import_path }}/internal/version.Commit=${COMMIT} -X {{ cookiecutter.import_path }}/internal/version.Date=${DATE}" \
    -o /app/cli \
    ./cmd/cli

# ---- CLI runtime target ----
FROM gcr.io/distroless/static-debian12:nonroot AS cli

WORKDIR /app

COPY --from=cli-build /app/cli .

ENTRYPOINT ["./cli"]

{% endif %}{% if cookiecutter.include_web == "y" %}
# ---- Web compile stage ----
FROM builder AS web-build

ARG VERSION=dev
ARG COMMIT=unknown
ARG DATE=unknown
{% if cookiecutter.include_frontend == "y" and cookiecutter.include_web == "y" %}
COPY --from=frontend-build /src/build ./cmd/{{ cookiecutter.project_slug }}/dist
{% endif %}

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w -X {{ cookiecutter.import_path }}/internal/version.Version=${VERSION} -X {{ cookiecutter.import_path }}/internal/version.Commit=${COMMIT} -X {{ cookiecutter.import_path }}/internal/version.Date=${DATE}" \
    -o /app/{{ cookiecutter.project_slug }} \
    ./cmd/{{ cookiecutter.project_slug }}

# ---- Web runtime target ----
FROM gcr.io/distroless/static-debian12:nonroot AS web

WORKDIR /app

COPY --from=web-build /app/{{ cookiecutter.project_slug }} .
COPY --from=builder /src/static ./static

EXPOSE 8080

ENTRYPOINT ["./{{ cookiecutter.project_slug }}"]

{% endif %}
