import { defineConfig } from '@playwright/test';

export default defineConfig({
	testDir: './tests/e2e',
	fullyParallel: true,
	forbidOnly: !!process.env.CI,
	retries: process.env.CI ? 2 : 0,
	workers: process.env.CI ? 2 : 4,
	timeout: 60_000,
	// Playwright expects reporter tuples when an array is supplied.
	reporter: process.env.CI ? [['blob'], ['line']] : 'list',
	use: {
		baseURL: process.env.E2E_FRONTEND_URL || 'http://localhost:5173',
		testIdAttribute: 'data-testid',
		trace: 'on-first-retry',
		screenshot: 'only-on-failure',
		video: 'retain-on-failure',
		actionTimeout: 30_000,
		navigationTimeout: 30_000
	},
	webServer: {
		command: 'npm run dev -- --port 5173 --strictPort',
		url: 'http://localhost:5173',
		reuseExistingServer: !process.env.CI
	},
	projects: [{ name: 'chromium', use: { channel: 'chromium' } }]
});
