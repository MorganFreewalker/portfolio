# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: dashboard.spec.ts >> Portfolio Dashboard >> should display projected returns chart
- Location: src/e2e/dashboard.spec.ts:33:3

# Error details

```
Error: expect(locator).toBeVisible() failed

Locator: getByRole('heading', { name: 'Projected Returns (Based on 7% Annual Growth)' })
Expected: visible
Timeout: 5000ms
Error: element(s) not found

Call log:
  - Expect "toBeVisible" with timeout 5000ms
  - waiting for getByRole('heading', { name: 'Projected Returns (Based on 7% Annual Growth)' })

```

# Page snapshot

```yaml
- generic [active] [ref=e1]:
  - generic [ref=e2]:
    - button "Русский" [ref=e5] [cursor=pointer]:
      - img [ref=e6]
    - paragraph [ref=e9]: Loading portfolio...
  - alert [ref=e10]
```

# Test source

```ts
  1  | import { test, expect } from '@playwright/test';
  2  | 
  3  | test.describe('Portfolio Dashboard', () => {
  4  |   test('should load dashboard with portfolio data', async ({ page }) => {
  5  |     await page.goto('/');
  6  |     
  7  |     await expect(page.getByText(/Loading portfolio/i)).toBeHidden({ timeout: 10000 });
  8  |     
  9  |     await expect(page.getByRole('heading', { name: 'Portfolio Dashboard' })).toBeVisible();
  10 |   });
  11 | 
  12 |   test('should display portfolio summary stats', async ({ page }) => {
  13 |     await page.goto('/');
  14 |     
  15 |     await expect(page.getByRole('heading', { name: 'Portfolio Dashboard' })).toBeVisible();
  16 |     
  17 |     await expect(page.getByText('Total Balance')).toBeVisible();
  18 |     await expect(page.getByText('Total PnL')).toBeVisible();
  19 |     await expect(page.getByText('Asset Count')).toBeVisible();
  20 |   });
  21 | 
  22 |   test('should display asset allocation chart', async ({ page }) => {
  23 |     await page.goto('/');
  24 |     
  25 |     await expect(page.getByRole('heading', { name: 'Asset Allocation' })).toBeVisible();
  26 |     
  27 |     const chartSection = page.locator('h5:has-text("Asset Allocation")').locator('..');
  28 |     await expect(chartSection).toBeVisible();
  29 |     
  30 |     await expect(chartSection.locator('canvas')).toBeVisible();
  31 |   });
  32 | 
  33 |   test('should display projected returns chart', async ({ page }) => {
  34 |     await page.goto('/');
  35 |     
> 36 |     await expect(page.getByRole('heading', { name: 'Projected Returns (Based on 7% Annual Growth)' })).toBeVisible();
     |                                                                                                        ^ Error: expect(locator).toBeVisible() failed
  37 |   });
  38 | 
  39 |   test('should display asset table with 5 assets', async ({ page }) => {
  40 |     await page.goto('/');
  41 |     
  42 |     await expect(page.getByRole('heading', { name: 'Assets' })).toBeVisible();
  43 |     
  44 |     await expect(page.getByRole('rowheader', { name: 'SBER' })).toBeVisible();
  45 |     await expect(page.getByRole('rowheader', { name: 'GAZP' })).toBeVisible();
  46 |     await expect(page.getByRole('rowheader', { name: 'LKOH' })).toBeVisible();
  47 |     await expect(page.getByRole('rowheader', { name: 'ALRS' })).toBeVisible();
  48 |     await expect(page.getByRole('rowheader', { name: 'MAGN' })).toBeVisible();
  49 |   });
  50 | 
  51 |   test('should show sync button', async ({ page }) => {
  52 |     await page.goto('/');
  53 |     
  54 |     const syncButton = page.getByRole('button', { name: /sync/i });
  55 |     await expect(syncButton).toBeVisible();
  56 |   });
  57 | });
  58 | 
  59 | test.describe('Portfolio Sync', () => {
  60 |   test('should sync assets when sync button clicked', async ({ page }) => {
  61 |     await page.goto('/');
  62 |     
  63 |     const syncButton = page.getByRole('button', { name: /sync/i });
  64 |     
  65 |     // Click sync and verify it completes without throwing an error
  66 |     // The sync status message may not appear due to async timing
  67 |     await syncButton.click();
  68 |     
  69 |     // Verify the button state returns to non-syncing
  70 |     await expect(syncButton).not.toHaveText('Syncing...');
  71 |   });
  72 | });
  73 | 
```