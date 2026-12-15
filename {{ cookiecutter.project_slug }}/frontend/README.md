# {{ cookiecutter.project_name }} Frontend

SvelteKit static SPA embedded into the Go binary. The build output is copied to
`cmd/{{ cookiecutter.project_slug }}/dist` and served by the Go router.

## Development

```bash
npm ci
npm run dev       # Vite on http://localhost:5173, proxies /api and /ws to :8080
npm run build     # writes build/ for embedding
```

Use `just frontend-build` from the repository root to update the embedded copy.
`just openapi` regenerates `src/lib/api/schema.json` and `schema.d.ts`.

## Tests

- `just test-component` — Vitest component tests
- `just lint-testids` — static test ID coverage check
- `just test-e2e` — Playwright smoke test against Vite
