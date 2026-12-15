---
name: frontend-best-practices
description: Guidance for the embedded SvelteKit SPA, Vite dev proxy, OpenAPI types, test IDs, and Playwright tests.
license: MIT
compatibility: Requires Node 26+, SvelteKit 3, Vite 8, and Go {{ cookiecutter.go_version }}.
---

# Frontend Best Practices

Use this when adding or changing SvelteKit routes, components, the API helper,
or browser tests in `frontend/`.

## Ground rules

- The production artifact is the **static build embedded in the Go binary** via
  `cmd/{{ cookiecutter.project_slug }}/web.go`; do not assume SSR or server
  endpoints exist. `ssr = false` and `prerender = false`.
- Build output goes to `frontend/build` and is copied into
  `cmd/{{ cookiecutter.project_slug }}/dist`. Keep `dist/.keep` tracked and ignore
  generated files; `just frontend-clean` must preserve the embed directory.
- Vite dev server on `:5173` proxies `/api` and `/ws` to `:8080`. Rebuild the
  embedded copy with `just frontend-build` to test the Go-served artifact.
- `just openapi` regenerates `docs/openapi.json`, `frontend/src/lib/api/schema.json`,
  and `schema.d.ts`; `just openapi-check` gates drift.
- API auth uses a Bearer token from `/api/v1/auth/login`. The auth middleware
  runs on `/api/` routes; SPA routes and `/_app/` assets are public.

## SvelteKit/Svelte

- Svelte 5 runes are enabled for project files. Prefer props/state/effects
  consistently; use `$props()`, `$state()`, `$effect()`.
- In layout-mounted components, route params do not automatically re-run
  initialization; react to `$page.params` changes or key the component.
- Wait for the hydration marker (`document.documentElement.dataset.hydrated === 'true'`)
  before interacting in browser tests; the root layout sets it.
- Do not swap bound inputs to a different binding pattern without testing; use
  explicit `value`/`oninput` where needed.

## API calls

- Use `apiFetch`/`buildUrl` from `$lib` (or `src/lib/api.js`) instead of raw
  `fetch` scattered through components. It JSON-encodes bodies, parses problem
  JSON errors (`detail`/`title`, status), and handles `204`/empty responses.
- Generated types live in `src/lib/api/schema.d.ts`; import them for new
  endpoints rather than hand-writing duplicate response types.

## Testing and accessibility

- Add `data-testid` to every interactive element (`button`, `input`, `select`,
  `textarea`, `a`). `just lint-testids` checks both directions: missing IDs on
  interactive elements and stale `getByTestId` references.
- Playwright tests live in `frontend/tests/e2e`; use `page.getByTestId()` and
  `.fill()` (never synthetic `evaluate` input events).
- Reporter entries in `playwright.config.js` are tuples (`[['blob'], ['line']]`);
  do not use an array of strings.
- Keep live/model-dependent tests in a separate opt-in config so
  `npx playwright test` never runs them by accident.
- Accessibility: status must not be conveyed by color alone; form errors need
  associations; preserve focus visibility and reduced-motion support.

## Verification

```bash
just fmt-check
just lint
just test
just test-component
just lint-testids
just openapi-check
just test-e2e
```
