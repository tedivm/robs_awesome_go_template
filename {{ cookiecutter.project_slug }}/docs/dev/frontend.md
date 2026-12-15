# Frontend

The frontend is a SvelteKit static SPA embedded in the Go binary. There is no
separate Node runtime in production.

## Structure

```text
frontend/
  src/routes/+page.svelte      SPA page
  src/lib/api.js               fetch helper and URL builder
  src/lib/api/schema.json      committed OpenAPI document copy
  src/lib/api/schema.d.ts      generated TypeScript types
  tests/components/            Vitest component tests
  tests/e2e/                   Playwright smoke test
  scripts/check-testids.mjs    test ID coverage checker
  vite.config.js               adapter-static + dev proxy + Vitest config
  playwright.config.js         Playwright config (tuple reporters)
```

## Embedding and build flow

- `frontend/build` is ignored. `just frontend-build` runs `npm ci`, builds the
  SPA, cleans generated files from `cmd/{{ cookiecutter.project_slug }}/dist`
  except `.keep`, and copies the build output there.
- `cmd/{{ cookiecutter.project_slug }}/web.go` embeds `dist` with
  `//go:embed all:dist`. It preloads `index.html`, serves hashed assets under
  `/_app/` and `/assets/` with immutable caching, serves other existing root
  files (for example `robots.txt`), and falls back to `index.html` only for
  document navigation paths. Missing build output returns a clear 503 message.
- Keep the placeholder `cmd/{{ cookiecutter.project_slug }}/dist/.keep`. `just
  frontend-clean` removes generated files but preserves the directory so
  `go build ./...` works without Node installed.
- The auth middleware protects `/api/` routes; SPA routes and assets are
  public. Review the CSP in `internal/app/router.go` if you add inline scripts
  or external connections.

## Development

```bash
just frontend-install
just dev                 # air on :8080 and Vite on :5173 with /api and /ws proxy
just frontend-build      # rebuild the embedded copy served by :8080
```

`Vite` runs on `http://localhost:5173` and proxies `/api` and `/ws` to the
Go server. Re-run `just frontend-build` (or restart `just dev`) to refresh the
embedded copy served by `:8080`.

## OpenAPI types

`just openapi` writes `docs/openapi.json`, copies it to
`frontend/src/lib/api/schema.json`, and runs `openapi-typescript` to update
`schema.d.ts`. `just openapi-check` fails on drift and calls Go/npm directly so
it works in CI without `just` installed. Commit all changed generated files.

## Tests

- `just test-component` runs Vitest component tests.
- `just lint-testids` checks that interactive elements have `data-testid` and
  that every test ID used in tests exists in the source.
- `just test-e2e` runs the Playwright smoke suite (Vite is started by
  Playwright's web server; install Chromium on first run).
