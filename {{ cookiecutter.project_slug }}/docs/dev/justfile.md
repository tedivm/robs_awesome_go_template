# Justfile

[just](https://justfile.com/) is the task runner. Run `just` with no arguments to list recipes. The justfile uses `set dotenv-load := true` to load `.env` automatically.

## Core recipes

| Recipe | Description |
|--------|-------------|
| `just install` | Download Go modules and install pinned tools (golangci-lint v2, govulncheck, gotestsum{% if cookiecutter.include_orm == "y" %}, goose{% endif %}{% if cookiecutter.include_web == "y" %}, air{% endif %}{% if cookiecutter.include_frontend == "y" and cookiecutter.include_web == "y" %}, frontend npm dependencies{% endif %}) |
| `just test` | Cached race-enabled Go test suite |
| `just test-ci` | Uncached `-count=1` Go suite |
| `just test-verbose` | Verbose race tests |
| `just test-coverage` | Coverage profile and function summary |
| `just test-go <args>` | Targeted Go tests |
| `just test-watch` | Rerun tests on change with gotestsum |
| `just lint` | Full golangci-lint run |
| `just lint-check` | golangci-lint run `--new` |
| `just fmt`, `just fmt-check`, `just vet` | Formatting and vet |
| `just chores` | `fmt`, `lint`, `vet` |
| `just vuln-check` | govulncheck |
{% if cookiecutter.include_web == "y" %}| `just build`, `just run`, `just dev` | Build/run/dev server (Air hot reload) |
| `just openapi`, `just openapi-check`, `just update-snapshots` | OpenAPI document generation, drift check, handler snapshots |
{% endif %}{% if cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y" %}| `just build-cli`, `just run-cli` | Build/run CLI |
{% endif %}{% if cookiecutter.include_workers == "y" %}| `just run-workers` | Run worker command |
{% endif %}{% if cookiecutter.include_orm == "y" %}| `just migrate-plan`, `just migrate-apply`, `just migrate-down` | Migration status/apply/rollback |
| `just migrate-create <name>` | Create matching dialected migrations (requires Atlas) |
| `just migrate-validate` | Atlas migration validation |
| `just schema-freeze`, `just schema-check`, `just schema-diff` | Schema generation/parity checks |
{% endif %}{% if cookiecutter.include_orm == "y" and cookiecutter.include_docker == "y" and (cookiecutter.include_web == "y" or cookiecutter.include_workers == "y" or cookiecutter.include_cli == "y") %}| `just test-postgres`, `just pg-test-clean` | Isolated PostgreSQL test stack on port 5433 |
{% endif %}{% if cookiecutter.include_docker == "y" and (cookiecutter.include_web == "y" or cookiecutter.include_workers == "y" or cookiecutter.include_cli == "y" and cookiecutter.include_orm == "y") %}| `just docker-build` | Build runtime image target(s) |
| `just docker-up`, `just docker-down` | Start/stop dev Compose stack |
{% if cookiecutter.include_web == "y" or cookiecutter.include_workers == "y" %}| `just docker-up-prod` | Start production Compose stack |
{% endif %}{% endif %}{% if cookiecutter.include_frontend == "y" and cookiecutter.include_web == "y" %}| `just frontend-install`, `just frontend-dev`, `just frontend-build`, `just frontend-clean` | Frontend dependencies/dev/build/clean (preserves embed placeholder) |
| `just test-component`, `just test-component-watch` | Vitest component tests |
| `just lint-testids` | Test ID coverage check |
| `just test-e2e` | Playwright smoke test |
{% endif %}
## Notes

- Build ldflags interpolate `VERSION`, `COMMIT`, and `DATE` from environment variables (defaults `0.0.0-dev`, `unknown`, `unknown`).
- Docker builds use named runtime targets (`web`, `cli`, `worker`) rather than compiler stages.
- Tool versions are pinned near the top of the justfile; keep them aligned with CI and `.pre-commit-config.yaml`.
- `just` is not required on CI runners for scripts; CI scripts call Go/npm directly.
