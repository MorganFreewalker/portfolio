import { test, expect } from '@playwright/test';

test.describe('Ticker Search and Auto-fill', () => {
  const API_URL = 'http://localhost:8080';

  test.beforeAll(async () => {
    // Wait for backend to be ready
    const backendReady = await fetch(`${API_URL}/api/v1/portfolio`);
    expect(backendReady.ok).toBe(true);
  });

  test('should search for SBER ticker and auto-fill name and type', async ({ page }) => {
    await page.goto('/');
    
    // Click "Add Asset" button
    await page.getByRole('button', { name: 'Add Asset' }).click();
    
    // Wait for dialog to open
    await page.waitForSelector('text=Add New Asset');
    
    // Type SBER in ticker field
    await page.fill('input[placeholder="Ticker (required)"]', 'SBER');
    
    // Wait for autocomplete suggestions
    await page.waitForSelector('text=SBER');
    
    // Click on the first suggestion (SBER)
    await page.click('li:has-text("SBER")');
    
    // Wait for auto-fill to complete
    await page.waitForTimeout(1000);
    
    // Check that name is auto-filled
    const nameField = page.locator('input[placeholder="Name"]');
    await expect(nameField).toHaveValue(/SBER/);
    
    // Check that type is STOCK
    const typeField = page.locator('input[placeholder="Type"]');
    await expect(typeField).toHaveValue('Stock (STOCK)');
  });

  test('should search for SU26254RMFS1 (bond) and auto-fill type as BOND', async ({ page }) => {
    await page.goto('/');
    
    // Click "Add Asset" button
    await page.getByRole('button', { name: 'Add Asset' }).click();
    
    // Wait for dialog to open
    await page.waitForSelector('text=Add New Asset');
    
    // Type SU26254RMFS1 in ticker field
    await page.fill('input[placeholder="Ticker (required)"]', 'SU26254RMFS1');
    
    // Wait for autocomplete suggestions
    await page.waitForSelector('text=ОФЗ');
    
    // Click on the suggestion
    await page.click('li:has-text("ОФЗ")');
    
    // Wait for auto-fill to complete
    await page.waitForTimeout(1000);
    
    // Check that name is auto-filled
    const nameField = page.locator('input[placeholder="Name"]');
    await expect(nameField).toHaveValue('ОФЗ 26254');
    
    // Check that type is BOND
    const typeField = page.locator('input[placeholder="Type"]');
    await expect(typeField).toHaveValue('Bond (BOND)');
  });
});
