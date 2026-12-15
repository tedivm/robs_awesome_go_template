import { expect, test } from '@playwright/test';

test('serves the SPA shell and hydrates', async ({ page }) => {
	await page.goto('/');
	await expect(page.getByTestId('home-title')).toBeVisible();
	await expect(page.locator('html')).toHaveAttribute('data-hydrated', 'true');
});
