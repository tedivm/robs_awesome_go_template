# GitHub

## Workflows

All workflows use minimal top-level `permissions`, concurrency groups, timeouts, and SHA-pinned actions. Dependabot (`.github/dependabot.yaml`) updates GitHub Actions, Go modules{% if cookiecutter.include_docker == "y" and (cookiecutter.include_web == "y" or cookiecutter.include_workers == "y" or cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y") %}, and Docker images{% endif %}.

| Workflow | Triggers | Purpose |
|----------|----------|---------|
| `build.yaml` | push, PR | `go build ./...`, `go vet ./...`{% if cookiecutter.include_web == "y" or cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y" %}; GoReleaser config check and snapshot build{% endif %} |
| `test.yaml` | push, PR | Race-enabled Go tests with coverage artifact |
| `lint.yaml` | push, PR | `go mod tidy -diff`, golangci-lint v2.15.0 |
| `license.yaml` | push, PR | `go-licenses` forbidden-license check |
| `security.yaml` | push, PR, weekly | `govulncheck`{% if cookiecutter.include_docker == "y" and (cookiecutter.include_web == "y" or cookiecutter.include_workers == "y" or cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y") %}, Trivy image scan{% endif %} |
{% if cookiecutter.include_orm == "y" %}| `integration.yaml` | push, PR | Go tests against PostgreSQL 17.12 |
{% endif %}{% if cookiecutter.include_web == "y" or cookiecutter.include_orm == "y" %}| `contract.yaml` | push, PR | OpenAPI snapshot/drift{% if cookiecutter.include_web == "y" %} and frontend types{% endif %}{% if cookiecutter.include_orm == "y" %}, migration immutability, schema parity{% endif %} |
{% endif %}{% if cookiecutter.include_docker == "y" and (cookiecutter.include_web == "y" or cookiecutter.include_workers == "y" or cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y") %}| `docker.yaml` | push, PR, tags | Multi-arch image builds; pushes to GHCR on main/tags, builds on PR without pushing |
{% endif %}{% if cookiecutter.include_web == "y" or cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y" %}| `release.yaml` | `v*` tags | GoReleaser release and SPDX SBOM attachment |
{% endif %}
## Release and SBOM

{% if cookiecutter.include_web == "y" or cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y" %}
Tagging `vX.Y.Z` runs GoReleaser and attaches `sbom.spdx.json`. Docker images are published to GHCR with version tags. The GoReleaser configuration validates with `goreleaser check`, and pull requests run a single-target snapshot build. {% if cookiecutter.include_frontend == "y" and cookiecutter.include_web == "y" %}Release and release-check jobs install Node before GoReleaser's frontend build hooks.{% endif %}
{% else %}
This feature combination does not generate a release workflow or GoReleaser configuration.
{% endif %}

## Pre-commit

`.pre-commit-config.yaml` runs golangci-lint v2 on new code, a failing gofmt check, `go vet`, `go mod tidy`, and shellcheck. Install hooks with `pre-commit install`.

## Local checks

Use the same Go version as `.go-version`. The template checks run all generated feature combinations and validate Go builds/tests, `just` parsing, YAML, shell scripts, GoReleaser, golangci-lint config, and Compose config.
