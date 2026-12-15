#!/usr/bin/env bash
# Runs the Playwright smoke suite. Vite is started by Playwright's webServer.
set -euo pipefail

cd "$(dirname "$0")/.."

cd frontend
if [ ! -d node_modules ]; then
  npm ci
fi
npx playwright install chromium
npx playwright test "$@"
