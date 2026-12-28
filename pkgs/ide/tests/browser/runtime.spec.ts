import { expect, test } from '@playwright/test';

test('standalone runtime renders nested groups, measured sizes and mounted maximized drafts', async ({
    page,
}) => {
    await page.goto('/tests/browser/runtime.html');
    const first = page.getByRole('region', { name: 'Runtime one' });
    const second = page.getByRole('region', { name: 'Runtime two' });
    await expect(first.locator('[data-editor-group]')).toHaveCount(1);
    await expect(first.getByRole('tab', { name: 'Draft', exact: true })).toBeFocused();
    await second.getByRole('button', { name: 'Focus editor', exact: true }).click();
    await expect(second.getByRole('tab', { name: 'Draft', exact: true })).toBeFocused();
    await first.getByRole('button', { name: 'Split right', exact: true }).click();
    await first.getByRole('button', { name: 'Split down', exact: true }).click();
    await expect(first.locator('[data-editor-group]')).toHaveCount(3);
    await expect(second.locator('[data-editor-group]')).toHaveCount(1);
    const snapshot = () =>
        first
            .getByLabel('Editor snapshot')
            .textContent()
            .then((value) => JSON.parse(value!));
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

test('complete file host retains editors through modes and dispatches the canonical palette', async ({
    page,
}) => {
    const errors: string[] = [];
    page.on('pageerror', (error) => errors.push(error.message));
    await page.goto('/tests/browser/full.html');
    const host = page.getByRole('region', { name: 'Full workbench fixture' });
    const other = page.getByRole('application', { name: 'Other workbench' });
    const shell = page.getByRole('application', { name: 'Full workbench' });
    await expect(shell.locator('[data-editor-group]')).toHaveCount(1);
    await expect(shell.locator('.monaco-editor')).toBeVisible();
    const mountedEditor = shell.locator('.monaco-editor');
    await host.getByRole('button', { name: 'Full focus', exact: true }).click();
    await expect(mountedEditor).toBeVisible();
    await expect(shell.locator('[data-layout-region="primary-sidebar"]')).toBeHidden();
    await host.getByRole('button', { name: 'Full focus', exact: true }).click();
    await expect(shell.locator('[data-layout-region="primary-sidebar"]')).toBeVisible();
    await host.getByRole('button', { name: 'Full commands', exact: true }).click();
    const dialog = page.getByRole('dialog');
    await expect(dialog).toBeVisible();
    await dialog.getByRole('combobox').fill('>Zen');
    await dialog.getByRole('option', { name: /Zen mode/i }).click();
    await expect(dialog).toBeHidden();
    await expect(mountedEditor).toBeVisible();
    await expect(shell.locator('[data-region="header"]')).toBeHidden();
    await expect(other.locator('[data-region="header"]')).toBeVisible();
    await host.getByRole('button', { name: 'Full Zen', exact: true }).click();
    await expect(shell.locator('[data-region="header"]')).toBeVisible();
    await host.getByRole('button', { name: 'Unmount full workbench', exact: true }).click();
    await expect(shell).toHaveCount(0);
    await expect(page.getByRole('dialog')).toHaveCount(0);
    expect(errors).toEqual([]);
});
