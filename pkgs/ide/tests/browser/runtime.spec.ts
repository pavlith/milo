import { expect, test, type Page } from '@playwright/test';

declare global {
    interface Window {
        reportResizeLoop(message: string): Promise<void>;
    }
}

async function openFullWorkbench(page: Page) {
    const errors: string[] = [];
    page.on('pageerror', error => errors.push(error.message));
    // Chromium reports observer loops as window errors without a Playwright pageerror.
    await page.exposeFunction('reportResizeLoop', (message: string) => {
        errors.push(message);
    });
    await page.addInitScript(() => {
        window.addEventListener('error', event => {
            if (event.message?.startsWith('ResizeObserver loop'))
                void window.reportResizeLoop(event.message);
        });
    });
    await page.goto('/tests/browser/full.html');
    return errors;
}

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
    const errors = await openFullWorkbench(page);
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
    await shell.locator('.monaco-editor textarea').first().focus();
    await page.keyboard.press('Control+Shift+P');
    const dialog = page.getByRole('dialog');
    await expect(dialog).toBeVisible();
    await dialog.getByRole('combobox').fill('>Zen');
    await dialog.getByRole('option', { name: /Zen mode/i }).click();
    await expect(dialog).toBeHidden();
    await expect(mountedEditor).toBeVisible();
    await expect(shell.locator('[data-region="header"]')).toBeHidden();
    await expect(other.locator('[data-region="header"]')).toBeVisible();
    await page.keyboard.press('Control+Shift+P');
    await expect(dialog).toBeVisible();
    await dialog.getByRole('combobox').fill('>Zen');
    await dialog.getByRole('option', { name: /Zen mode/i }).click();
    await expect(dialog).toBeHidden();
    await expect(shell.locator('[data-region="header"]')).toBeVisible();
    await host.getByRole('button', { name: 'Unmount full workbench', exact: true }).click();
    await expect(shell).toHaveCount(0);
    await expect(page.getByRole('dialog')).toHaveCount(0);
    expect(errors).toEqual([]);
});

test('contribution host retains view drafts and persisted visibility on the same renderer', async ({
    page,
}) => {
    const errors = await openFullWorkbench(page);
    const host = page.getByRole('region', { name: 'Contribution fixture' });
    await host.getByRole('button', { name: 'Files', exact: true }).click();
    const primary = host.locator('[data-region="primary"]');
    await primary.getByRole('textbox').fill('Navigation draft');
    await host.getByRole('button', { name: 'Contribution panel', exact: true }).click();
    const panel = host.locator('[data-region="panel"]');
    await panel.getByRole('textbox').fill('Panel draft');
    await host.getByRole('button', { name: 'Contribution maximize', exact: true }).click();
    await expect(host.locator('[data-region="editor"]')).toBeHidden();
    await expect(host.locator('[data-editor-group]')).toHaveCount(1);
    await host.getByRole('button', { name: 'Contribution focus', exact: true }).click();
    await expect(primary).toBeHidden();
    await expect(panel).toBeHidden();
    await host.getByRole('button', { name: 'Contribution focus', exact: true }).click();
    await expect(primary.getByRole('textbox')).toHaveValue('Navigation draft');
    await expect(panel.getByRole('textbox')).toHaveValue('Panel draft');
    await host.getByRole('button', { name: 'Contribution primary', exact: true }).click();
    await expect(primary).toBeHidden();
    await host.getByRole('button', { name: 'Contribution remount', exact: true }).click();
    await expect(host.locator('[data-editor-group]')).toHaveCount(0);
    await host.getByRole('button', { name: 'Contribution remount', exact: true }).click();
    await expect(host.locator('[data-editor-group]')).toHaveCount(1);
    await expect(primary).toBeHidden();
    await expect(panel).toBeVisible();
    expect(errors).toEqual([]);
});

test('shared tree selects visible ranges by keyboard and restores focus after inline rename', async ({
    page,
}) => {
    await page.goto('/tests/browser/full.html');
    const tree = page.getByRole('region', { name: 'Tree fixture' });
    await tree.getByRole('button', { name: 'One', exact: true }).click();
    await page.keyboard.press('Shift+ArrowDown');
    await expect(tree.getByLabel('Tree selection')).toHaveText('one,two');
    await expect(tree.getByRole('button', { name: 'Two', exact: true })).toBeFocused();
    await page.keyboard.press('F2');
    const rename = tree.getByRole('textbox', { name: 'Rename item' });
    await expect(rename).toBeFocused();
    await rename.fill('Renamed');
    await page.keyboard.press('Enter');
    await expect(tree.getByRole('button', { name: 'Renamed', exact: true })).toBeFocused();
    await page.keyboard.press('Control+a');
    await expect(tree.getByLabel('Tree selection')).toHaveText('folder,one,two,three');
});

test('standalone renders direct runtime contributions, shares sidebar navigation and keeps hosts isolated', async ({
    page,
}) => {
    const errors = await openFullWorkbench(page);
    const fixture = page.getByRole('region', { name: 'Full workbench fixture' });
    const first = page.getByRole('application', { name: 'Full workbench' });
    const second = page.getByRole('application', { name: 'Other workbench' });
    const primary = first.locator('[data-layout-region="primary-sidebar"]');
    await first.getByRole('button', { name: 'Direct', exact: true }).click();
    await primary.getByRole('textbox').fill('Direct draft');
    // Moving a keyed node recreates its browsing context even when the element is reused.
    const input = primary.getByRole('textbox');
    await input.evaluate(element => {
        const frame = document.createElement('iframe');
        frame.title = 'Retained surface';
        frame.srcdoc = '<input aria-label="Surface draft">';
        element.after(frame);
    });
    const retained = primary.frameLocator('iframe[title="Retained surface"]').getByRole('textbox');
    await retained.fill('Retained surface draft');
    const width = (await primary.boundingBox())!.width;
    await expect(second.getByRole('button', { name: 'Direct', exact: true })).toHaveAttribute(
        'aria-expanded',
        'false'
    );
    await primary.getByRole('button', { name: 'Direct navigation', exact: true }).click();
    const panel = first.locator('[data-layout-region="bottom-panel"]');
    await expect(panel.getByRole('textbox')).toBeVisible();
    await panel.getByRole('textbox').fill('Direct panel draft');
    await fixture.getByRole('button', { name: 'Add other panel', exact: true }).click();
    await expect(panel.getByRole('textbox')).toHaveValue('Direct panel draft');
    await first.getByRole('button', { name: 'Direct secondary', exact: true }).click();
    const secondary = first.locator('[data-layout-region="secondary-sidebar"]');
    await expect(secondary.getByRole('textbox')).toBeVisible();
    await secondary.getByRole('button', { name: /Close Direct secondary/i }).click();
    await expect(secondary).toBeHidden();
    await expect(first.locator('[data-region="footer"]').getByRole('textbox')).toBeVisible();
    await first.getByRole('button', { name: 'Extension before', exact: true }).click();
    await fixture.getByRole('button', { name: 'Update view', exact: true }).click();
    await expect(first.getByRole('button', { name: 'Extension after', exact: true })).toBeVisible();
    await expect(primary.getByRole('heading', { name: 'Extension after', exact: true })).toBeVisible();
    await expect(second.getByRole('button', { name: 'Extension before', exact: true })).toBeVisible();
    await first.getByRole('button', { name: 'Direct', exact: true }).click();
    await expect(primary.getByRole('textbox')).toHaveValue('Direct draft');
    await expect(retained).toHaveValue('Retained surface draft');
    expect((await primary.boundingBox())!.width).toBe(width);
    await first.getByRole('button', { name: 'Direct', exact: true }).click();
    await expect(primary).toBeHidden();
    await first.getByRole('button', { name: 'Direct', exact: true }).click();
    await expect(retained).toHaveValue('Retained surface draft');
    await fixture.getByRole('button', { name: 'Dispose direct owner', exact: true }).click();
    await expect(first.getByRole('button', { name: 'Direct', exact: true })).toHaveCount(0);
    await expect(first.locator('[data-region="footer"]').getByRole('textbox')).toHaveCount(0);
    await expect(first.getByRole('tab', { name: 'Direct panel', exact: true })).toHaveCount(0);
    await expect(second.getByRole('button', { name: 'Direct', exact: true })).toBeVisible();
    expect(errors).toEqual([]);
});
