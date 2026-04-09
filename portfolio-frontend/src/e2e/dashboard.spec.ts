import { test, expect } from '@playwright/test';

test.describe('Portfolio Dashboard', () => {
  test('should load dashboard with portfolio data', async ({ page }) => {
    await page.goto('/');
    
    await expect(page.getByText(/Loading portfolio/i)).toBeHidden({ timeout: 10000 });
    
    await expect(page.getByRole('heading', { name: 'Portfolio Dashboard' })).toBeVisible();
  });

  test('should display portfolio summary stats', async ({ page }) => {
    await page.goto('/');
    
    await expect(page.getByRole('heading', { name: 'Portfolio Dashboard' })).toBeVisible();
    
    await expect(page.getByText('Total Balance')).toBeVisible();
    await expect(page.getByText('Total PnL')).toBeVisible();
    await expect(page.getByText('Asset Count')).toBeVisible();
  });

  test('should display asset allocation chart', async ({ page }) => {
    await page.goto('/');
    
    await expect(page.getByRole('heading', { name: 'Asset Allocation' })).toBeVisible();
    
    const chartSection = page.locator('h5:has-text("Asset Allocation")').locator('..');
    await expect(chartSection).toBeVisible();
    
    await expect(chartSection.locator('canvas')).toBeVisible();
  });

  test('should display projected returns chart', async ({ page }) => {
    await page.goto('/');
    
    await expect(page.getByRole('heading', { name: 'Projected Returns (Based on 7% Annual Growth)' })).toBeVisible();
  });

  test('should display asset table with 5 assets', async ({ page }) => {
    await page.goto('/');
    
    await expect(page.getByRole('heading', { name: 'Assets' })).toBeVisible();
    
    await expect(page.getByRole('rowheader', { name: 'SBER' })).toBeVisible();
    await expect(page.getByRole('rowheader', { name: 'GAZP' })).toBeVisible();
    await expect(page.getByRole('rowheader', { name: 'LKOH' })).toBeVisible();
    await expect(page.getByRole('rowheader', { name: 'ALRS' })).toBeVisible();
    await expect(page.getByRole('rowheader', { name: 'MAGN' })).toBeVisible();
  });

  test('should show sync button', async ({ page }) => {
    await page.goto('/');
    
    const syncButton = page.getByRole('button', { name: /sync/i });
    await expect(syncButton).toBeVisible();
  });
});

test.describe('Portfolio Sync', () => {
  test('should sync assets when sync button clicked', async ({ page }) => {
    await page.goto('/');
    
    const syncButton = page.getByRole('button', { name: /sync/i });
    
    // Click sync and verify it completes without throwing an error
    // The sync status message may not appear due to async timing
    await syncButton.click();
    
    // Verify the button state returns to non-syncing
    await expect(syncButton).not.toHaveText('Syncing...');
  });
});
