import { expect, test } from '@playwright/test';

test.beforeEach(async ({ page }) => {
    await page.goto('/tests/browser/');
});

test('isolates portal colors, traps focus and restores the opener on Escape', async ({ page }) => {
    const opener = page.getByRole('button', { name: 'Open Dark', exact: true });
    await opener.click();
    const dialog = page.getByRole('dialog', { name: 'Dark dialog' });
    await expect(dialog).toHaveCSS('color', 'rgb(222, 223, 228)');
    await expect(dialog).toHaveCSS('background-color', 'rgb(25, 27, 32)');
    for (let i = 0; i < 6; i++) {
        await page.keyboard.press('Tab');
        expect(await dialog.evaluate((el) => el.contains(document.activeElement))).toBe(true);
    }
    await page.keyboard.press('Escape');
    await expect(dialog).not.toBeVisible();
    // Dialogs opened through a host button have no Bits Trigger registration.
    // The host's pre-open focus is still restored by the focus scope.
    await expect(opener).toBeFocused();
    await page.getByRole('button', { name: 'Open Light', exact: true }).click();
    await expect(page.getByRole('dialog', { name: 'Light dialog' })).toHaveCSS(
        'color',
        'rgb(38, 41, 51)'
    );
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
    await page.evaluate(() =>
        (
            Array.from(document.querySelectorAll('button')).find(
                (b) => b.textContent === 'Toggle scopes'
            ) as HTMLButtonElement
        ).click()
    );
    await expect(page.getByRole('dialog')).toHaveCount(0);
    await page.getByRole('button', { name: 'Toggle scopes' }).click();
    await page.getByRole('button', { name: 'Open Light', exact: true }).click();
    await expect(page.getByRole('dialog', { name: 'Light dialog' })).toBeVisible();
});

test('shared toolbar skips unavailable actions and preserves text editing keys', async ({ page }) => {
    const toolbar = page.getByRole('toolbar', { name: 'Actions' });
    await toolbar.getByRole('button', { name: 'Start', exact: true }).focus();
    await page.keyboard.press('ArrowRight');
    await expect(toolbar.getByRole('button', { name: 'End', exact: true })).toBeFocused();
    await page.keyboard.press('Home');
    await expect(toolbar.getByRole('button', { name: 'Start', exact: true })).toBeFocused();
    const input = toolbar.getByRole('textbox');
    await input.fill('abc');
    await page.keyboard.press('Home');
    await expect(input).toBeFocused();
    expect(await input.evaluate((el) => (el as HTMLInputElement).selectionStart)).toBe(0);
});

test('shared picker filters caller-owned results, selects by keyboard and restores focus', async ({
    page,
}) => {
    const opener = page.getByRole('button', { name: 'Open picker', exact: true });
    await opener.click();
    const dialog = page.getByRole('dialog', { name: 'Choose item' });
    const input = dialog.getByRole('combobox');
    await expect(input).toBeFocused();
    await input.fill('bet');
    await expect(dialog.getByRole('option')).toHaveCount(1);
    await page.keyboard.press('ArrowDown');
    await page.keyboard.press('Enter');
    await expect(page.getByLabel('Chosen item')).toHaveText('Beta');
    await expect(opener).toBeFocused();
});

test('editor tabs keep content mounted and respect host close decisions', async ({ page }) => {
    const fixture = page.getByRole('region', { name: 'Editor fixture' });
    const input = fixture.getByRole('textbox', { name: 'Persistent editor input' });
    await input.fill('Keep this draft');
    await fixture.getByRole('tab', { name: 'First', exact: true }).focus();
    await page.keyboard.press('ArrowRight');
    await expect(fixture.getByRole('tab', { name: 'Second', exact: true })).toBeFocused();
    await expect(fixture.getByLabel('Active document')).toHaveText('Second');
    await expect(input).toHaveValue('Keep this draft');
    await page.keyboard.press('End');
    await expect(fixture.getByRole('tab', { name: 'Protected', exact: true })).toBeFocused();
    await page.keyboard.press('ArrowRight');
    await expect(fixture.getByRole('tab', { name: 'First', exact: true })).toBeFocused();
    await page.keyboard.press('Home');
    await page.keyboard.press('ArrowRight');
    await expect(fixture.getByRole('tab', { name: 'Second', exact: true })).toBeFocused();
    await page.keyboard.press('Control+ArrowRight');
    await expect(fixture.getByRole('tab', { name: 'Second', exact: true })).toBeFocused();
    await fixture.evaluate(element => element.setAttribute('dir', 'rtl'));
    await page.keyboard.press('ArrowRight');
    await expect(fixture.getByRole('tab', { name: 'First', exact: true })).toBeFocused();
    await fixture.evaluate(element => element.removeAttribute('dir'));
    await page.keyboard.press('ArrowRight');
    await fixture.getByRole('button', { name: 'Close Protected', exact: true }).click();
    await expect(fixture.getByRole('tab', { name: 'Protected', exact: true })).toBeVisible();
    await fixture.getByRole('button', { name: 'Close Second', exact: true }).click();
    await expect(fixture.getByRole('tab', { name: 'Second', exact: true })).toHaveCount(0);
    await expect(fixture.getByRole('tab', { name: 'First', exact: true })).toBeFocused();
    await expect(input).toHaveValue('Keep this draft');
});

test('shared settings controls update IDE preferences and locale', async ({ page }) => {
    const settings = page.getByRole('region', { name: 'Settings fixture', exact: true });
    await settings.getByRole('switch', { name: 'Перенос строк', exact: true }).click();
    await expect(settings.getByLabel('Settings state')).toHaveText('wrap 14');
    const size = settings.getByRole('spinbutton', { name: 'Размер шрифта', exact: true });
    await size.fill('50');
    await size.press('Tab');
    await expect(size).toHaveValue('32');
    await settings.getByRole('combobox', { name: 'Язык интерфейса', exact: true }).selectOption('en');
    await expect(settings.getByRole('switch', { name: 'Word wrap', exact: true })).toBeChecked();
    await expect(settings.getByRole('spinbutton', { name: 'Font size', exact: true })).toHaveValue('32');
});

test('scoped portal controls follow the owning IDE density', async ({ page }) => {
    await page.getByRole('button', { name: 'Density Dark', exact: true }).click();
    await page.getByRole('button', { name: 'Open Dark', exact: true }).click();
    let dialog = page.getByRole('dialog', { name: 'Dark dialog' });
    await expect(dialog.getByRole('button', { name: 'First action' })).toHaveCSS('min-height', '36px');
    await page.keyboard.press('Escape');
    await page.getByRole('button', { name: 'Open Light', exact: true }).click();
    dialog = page.getByRole('dialog', { name: 'Light dialog' });
    await expect(dialog.getByRole('button', { name: 'First action' })).toHaveCSS('min-height', '28px');
});

test('imports a user theme through Settings and confirms removal', async ({ page }) => {
    const settings = page.getByRole('region', { name: 'Settings fixture', exact: true });
    await settings.locator('input[type="file"]').setInputFiles('tests/browser/fixtures/ocean.json');
    const shell = settings.getByRole('combobox', { name: 'Тема оболочки', exact: true });
    await expect(shell).toHaveValue('user:Ocean');
    await settings.getByRole('button', { name: 'Удалить тему Ocean', exact: true }).click();
    const confirm = page.getByRole('dialog', { name: 'Удалить тему Ocean?', exact: true });
    await confirm.getByRole('button', { name: 'Подтвердить', exact: true }).click();
    await expect(shell).toHaveValue('vs-dark');
    await expect(settings.getByRole('button', { name: 'Удалить тему Ocean', exact: true })).toHaveCount(
        0
    );
});
