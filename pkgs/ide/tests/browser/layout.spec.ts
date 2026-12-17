import { expect, test } from '@playwright/test';

test('recursive layout keeps instance visibility and split references independent', async ({ page }) => {
    await page.goto('/tests/browser/layout.html');
    const first = page.getByRole('region', { name: 'First' });
    const second = page.getByRole('region', { name: 'Second' });
    await expect(first.getByTestId('editor-group:1')).toBeVisible();
    await expect(first.getByTestId('editor-group:2')).toBeVisible();
    await expect(first.getByLabel('Registered splits')).toHaveText('3');
    await first.getByRole('button', { name: 'Toggle sidebar' }).click();
    await expect(first.getByTestId('primary-sidebar')).toHaveCount(0);
    await expect(second.getByTestId('primary-sidebar')).toBeVisible();
    await first.getByRole('button', { name: 'Show panel' }).click();
    await first.getByRole('button', { name: 'Maximize panel' }).click();
    await expect(first.getByTestId('editor-group:1')).toHaveCount(0);
    await expect(first.getByTestId('bottom-panel')).toBeVisible();
    await expect(first.getByLabel('Registered splits')).toHaveText('2');
    await expect(second.getByLabel('Registered splits')).toHaveText('3');
    await first.getByRole('button', { name: 'Maximize panel' }).click();
    await expect(first.getByTestId('editor-group:1')).toBeVisible();
    await expect(first.getByLabel('Registered splits')).toHaveText('3');
});
