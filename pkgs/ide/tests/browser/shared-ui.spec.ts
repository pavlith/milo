import { expect, test } from '@playwright/test';

test.beforeEach(async ({ page }) => { await page.goto('/tests/browser/'); });

test('isolates portal colors, traps focus and restores the opener on Escape', async ({ page }) => {
    const opener = page.getByRole('button', { name: 'Open Dark', exact: true });
    await opener.click();
    const dialog = page.getByRole('dialog', { name: 'Dark dialog' });
    await expect(dialog).toHaveCSS('color', 'rgb(222, 223, 228)');
    await expect(dialog).toHaveCSS('background-color', 'rgb(25, 27, 32)');
    for (let i = 0; i < 6; i++) {
        await page.keyboard.press('Tab');
        expect(await dialog.evaluate(el => el.contains(document.activeElement))).toBe(true);
    }
    await page.keyboard.press('Escape');
    await expect(dialog).not.toBeVisible();
    // Dialogs opened through a host button have no Bits Trigger registration.
    // The host's pre-open focus is still restored by the focus scope.
    await expect(opener).toBeFocused();
    await page.getByRole('button', { name: 'Open Light', exact: true }).click();
    await expect(page.getByRole('dialog', { name: 'Light dialog' })).toHaveCSS('color', 'rgb(38, 41, 51)');
});

test('updates a scoped menu theme and skips disabled items with the keyboard', async ({ page }) => {
    await page.getByText('Menu Dark', { exact: true }).click({ button: 'right' });
    const menu = page.getByRole('menu');
    await expect(menu).toHaveCSS('color', 'rgb(222, 223, 228)');
    await page.keyboard.press('ArrowDown');
    await expect(page.getByRole('menuitem', { name: 'First Dark' })).toBeFocused();
    await page.keyboard.press('ArrowDown');
    await expect(page.getByRole('menuitem', { name: 'Last Dark' })).toBeFocused();
    await page.keyboard.press('Escape');
    await page.getByRole('button', { name: 'Switch Dark' }).click();
    await page.getByText('Menu Dark', { exact: true }).click({ button: 'right' });
    await expect(page.getByRole('menu')).toHaveCSS('color', 'rgb(38, 41, 51)');
});

test('cleans up open portals on unmount and leaves host typography intact', async ({ page }) => {
    const host = page.locator('#host');
    await expect(host).toHaveCSS('font-size', '32px');
    await expect(host).toHaveCSS('margin-top', '21.44px');
    await page.getByRole('button', { name: 'Open Dark', exact: true }).click();
    await page.evaluate(() => (Array.from(document.querySelectorAll('button')).find(b => b.textContent === 'Toggle scopes') as HTMLButtonElement).click());
    await expect(page.getByRole('dialog')).toHaveCount(0);
    await page.getByRole('button', { name: 'Toggle scopes' }).click();
    await page.getByRole('button', { name: 'Open Light', exact: true }).click();
    await expect(page.getByRole('dialog', { name: 'Light dialog' })).toBeVisible();
});
