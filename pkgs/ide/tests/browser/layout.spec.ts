import { expect, test } from '@playwright/test';

test('recursive layout keeps instance visibility and split references independent', async ({ page }) => {
    await page.goto('/tests/browser/layout.html');
    const first = page.getByRole('region', { name: 'First' });
    const second = page.getByRole('region', { name: 'Second' });
    await expect(first.getByTestId('editor-group:1')).toBeVisible();
    await expect(first.getByTestId('editor-group:2')).toBeVisible();
    await expect(first.getByLabel('Registered splits')).toHaveText('3');
    await first.getByRole('button', { name: 'Toggle sidebar' }).click();
    await expect(first.getByTestId('primary-sidebar')).not.toBeVisible();
    await expect(first.getByTestId('primary-sidebar')).toHaveCount(1);
    await expect(second.getByTestId('primary-sidebar')).toBeVisible();
    await first.getByRole('textbox', { name: 'Editor draft' }).fill('Retained draft');
    await first.getByRole('button', { name: 'Show panel' }).click();
    await first.getByRole('button', { name: 'Maximize panel' }).click();
    await expect(first.getByTestId('editor-group:1')).not.toBeVisible();
    await expect(first.getByTestId('editor-group:1')).toHaveCount(1);
    await expect(first.getByTestId('bottom-panel')).toBeVisible();
    await expect(first.getByLabel('Registered splits')).toHaveText('3');
    await expect(second.getByLabel('Registered splits')).toHaveText('3');
    await first.getByRole('button', { name: 'Maximize panel' }).click();
    await expect(first.getByTestId('editor-group:1')).toBeVisible();
    await expect(first.getByRole('textbox', { name: 'Editor draft' })).toHaveValue('Retained draft');
    await expect(first.getByLabel('Registered splits')).toHaveText('3');
});

test('measured resize updates the model and survives hide/show and snapshot restoration', async ({
    page,
}) => {
    await page.goto('/tests/browser/layout.html');
    const first = page.getByRole('region', { name: 'First' });
    const sidebar = first.getByTestId('primary-sidebar');
    await first.getByRole('button', { name: 'Resize sidebar', exact: true }).click();
    await expect.poll(async () => Math.round((await sidebar.boundingBox())!.width)).toBe(210);
    await expect
        .poll(async () => {
            const snapshot = JSON.parse(
                (await first.getByLabel('Snapshot', { exact: true }).textContent())!
            );
            const primary = snapshot.root.children.find(
                (node: { id: string }) => node.id === 'primary-sidebar'
            );
            const main = snapshot.root.children.find((node: { id: string }) => node.id === 'main');
            return (primary.size.value / (primary.size.value + main.size.value)) * 100;
        })
        .toBeCloseTo(35);
    await first.getByRole('button', { name: 'Snapshot sizes', exact: true }).click();
    const snapshot = await first.getByLabel('Snapshot', { exact: true }).textContent();
    await first.getByRole('button', { name: 'Toggle sidebar', exact: true }).click();
    await first.getByRole('button', { name: 'Toggle sidebar', exact: true }).click();
    await expect.poll(async () => Math.round((await sidebar.boundingBox())!.width)).toBe(210);
    await first.getByRole('button', { name: 'Narrow sidebar', exact: true }).click();
    await expect.poll(async () => Math.round((await sidebar.boundingBox())!.width)).not.toBe(210);
    await first.getByRole('button', { name: 'Restore sizes', exact: true }).click();
    await expect.poll(async () => Math.round((await sidebar.boundingBox())!.width)).toBe(210);
    await expect(first.getByLabel('Snapshot', { exact: true })).toHaveText(snapshot!);
    await first.getByRole('separator').first().focus();
    await page.keyboard.press('ArrowRight');
    await expect.poll(async () => Math.round((await sidebar.boundingBox())!.width)).toBeGreaterThan(210);
});
