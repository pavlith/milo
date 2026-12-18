import { expect, test } from '@playwright/test';

test('standalone runtime renders nested groups, measured sizes and mounted maximized drafts', async ({ page }) => {
    await page.goto('/tests/browser/runtime.html');
    const first = page.getByRole('region', { name: 'Runtime one' });
    const second = page.getByRole('region', { name: 'Runtime two' });
    await expect(first.locator('[data-editor-group]')).toHaveCount(1);
    await first.getByRole('button', { name: 'Split right', exact: true }).click();
    await first.getByRole('button', { name: 'Split down', exact: true }).click();
    await expect(first.locator('[data-editor-group]')).toHaveCount(3);
    await expect(second.locator('[data-editor-group]')).toHaveCount(1);
    const snapshot = () => first.getByLabel('Editor snapshot').textContent().then(value => JSON.parse(value!));
    await expect.poll(async () => (await snapshot()).layout.root.children[1].direction).toBe('vertical');
    const draft = first.locator('[data-editor-group][data-focused="true"] input');
    await draft.fill('Keep draft');
    await first.getByRole('button', { name: 'Maximize group', exact: true }).click();
    await expect(first.locator('[data-editor-group]:visible')).toHaveCount(1);
    await expect(first.locator('[data-editor-group]')).toHaveCount(3);
    await first.getByRole('button', { name: 'Maximize group', exact: true }).click();
    await expect(draft).toHaveValue('Keep draft');
    await expect(first.locator('[data-editor-group]:visible')).toHaveCount(3);
    await expect(first.getByRole('separator')).toHaveCount(2);
    const divider = first.getByRole('separator').last();
    await divider.focus();
    const before = JSON.stringify((await snapshot()).layout);
    await page.keyboard.press('ArrowDown');
    await expect.poll(async () => JSON.stringify((await snapshot()).layout)).not.toBe(before);
});
