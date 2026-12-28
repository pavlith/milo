import { expect, test } from "@playwright/test";

test("Command Center opens the selected setting and restores focus on close", async ({ page }) => {
    await page.goto("/tests/browser/");
    const opener = page.getByText("Search", { exact: true });
    for (const [query, selector] of [
        ["Интерфейс", '[data-setting="settings.interface"] h2'],
        ["Размер шрифта интерфейса", '[data-setting="uiFontSize"] input'],
        ["Входящие связи", '[data-setting="direction"] select'],
    ]) {
        await opener.click();
        await page.locator("input:visible").fill(query);
        await page.getByRole("option").first().click();
        const target = page.locator(selector);
        await expect(target).toBeFocused();
        await expect(target).toBeInViewport();
        await page.keyboard.press("Escape");
        await expect(opener).toBeFocused();
    }
});

for (const [width, height, theme, density] of [[1100, 770, "vs", "compact"], [410, 475, "vs-dark", "comfortable"]]) {
    test(`settings ${width} ${theme} ${density}`, async ({ page }) => {
        const errors = [];
        await page.setViewportSize({ width, height });
        page.on("pageerror", error => errors.push(error.message));
        await page.goto(`/tests/browser/?theme=${theme}&density=${density}`);
        const button = name => page.getByRole("button", { name, exact: true });
        const opener = button("Open");
        await opener.click();
        const search = page.getByLabel("Поиск настроек");
        for (const [query, group] of [["Предпочтения", "settings.group.preferences"], ["Интерфейс", "settings.interface"]]) {
            await search.fill(query);
            await page.locator(".milo-settings-row:visible button").first().click();
            await expect(page.locator(`[data-setting="${group}"] h2`)).toBeFocused();
        }
        await search.fill("Размер шрифта");
        await expect(page.locator("mark").first()).toBeVisible();
        await page.locator(".milo-settings-row button").first().click();
        const size = page.getByLabel("Размер шрифта интерфейса");
        await expect(size).toBeFocused();
        await expect(size).toBeInViewport();
        await size.fill("19");
        await size.blur();
        await button("Сбросить категорию").click();
        await button("Сбросить").click();
        await expect(size).toHaveValue("13");
        await page.getByLabel("Плотность", { exact: true }).selectOption(density);
        await page.getByLabel("Тема оболочки").selectOption(theme);
        await search.fill("Аудио");
        await expect(page.getByText("Встроенные настройки", { exact: true })).toBeVisible();
        await expect(page.locator(".milo-settings-heading h2").last()).toContainText("Настройки плагинов");
        await button("Аудио").click();
        const endpoint = page.locator("#audio-Endpoint");
        await endpoint.fill("draft");
        const save = button("Сохранить настройки аудио");
        await expect(save).toBeEnabled();
        const viewport = page.locator("form .milo-settings-viewport");
        expect(await viewport.evaluate(el => el.scrollHeight > el.clientHeight)).toBe(true);
        await viewport.evaluate(el => el.scrollTop = el.scrollHeight);
        await expect(save).toBeInViewport();
        await expect(page.locator('[data-setting="AutoSpeak"]')).toBeInViewport();
        await search.fill("Плотность");
        await expect(page.locator(".milo-settings-row:visible")).toHaveCount(1);
        await button("Очистить поиск").click();
        await expect(search).toBeFocused();
        await search.fill("Озвучивать ответы");
        await page.locator(".milo-settings-row:visible button").first().click();
        await expect(page.locator('[data-setting="AutoSpeak"] [role=switch]')).toBeFocused();
        await expect(endpoint).toHaveValue("draft");
        await button("Общие").click();
        await button("Аудио").click();
        await expect(endpoint).toHaveValue("draft");
        await page.keyboard.press("Escape");
        await expect(page.getByRole("alertdialog")).toBeVisible();
        await page.getByRole("alertdialog").getByText("Отмена").click();
        await save.click();
        await page.keyboard.press("Escape");
        await expect(page.getByRole("alertdialog")).toHaveCount(0);
        await page.evaluate(() => window.finishSave(false));
        await expect(save).toBeEnabled();
        await expect(endpoint).toHaveValue("draft");
        await save.click();
        await page.evaluate(() => window.finishSave(true));
        await expect(button("Отмена")).toBeEnabled();
        await expect(save).toBeDisabled();
        await page.keyboard.press("Escape");
        await expect(opener).toBeFocused();
        expect(errors).toEqual([]);
    });
}

test("the complete appearance profile and imported theme survive a restart", async ({ page }) => {
    await page.goto("/tests/browser/");
    const open = page.getByText("Open", { exact: true });
    await open.click();
    await page.locator('input[type="file"]').setInputFiles({
        name: "Ocean.json", mimeType: "application/json",
        buffer: Buffer.from(JSON.stringify({ name: "Ocean", colors: { "editor.background": "#123456" } })),
    });
    const theme = page.getByLabel("Тема оболочки");
    await expect(theme).not.toHaveValue("system");
    const imported = await theme.inputValue();
    await page.getByLabel("Тема редактора").selectOption("vs");
    await page.getByLabel("Плотность").selectOption("touch");
    const values = { fontFamily: "Inter, sans-serif", uiFontSize: "16", iconSize: "20", radius: "8", spacing: "6" };
    for (const [id, value] of Object.entries(values)) {
        const field = page.locator(`[data-setting="${id}"] input`);
        await field.fill(value);
        await field.blur();
    }
    await page.getByRole("switch", { name: "Уменьшить движение" }).click();
    await page.reload();
    await open.click();
    await expect(theme).toHaveValue(imported);
    await expect(theme.locator("option", { hasText: "Ocean" })).toHaveCount(1);
    await expect(page.getByLabel("Тема редактора")).toHaveValue("vs");
    await expect(page.getByLabel("Плотность")).toHaveValue("touch");
    for (const [id, value] of Object.entries(values)) {
        await expect(page.locator(`[data-setting="${id}"] input`)).toHaveValue(value);
    }
    await expect(page.getByRole("switch", { name: "Уменьшить движение" })).toBeChecked();
});

test("appearance reset keeps imported themes and restores only visible preferences", async ({ page }) => {
    await page.goto("/tests/browser/?theme=system&density=compact");
    await page.getByText("Open").click();
    const reset = page.getByText("Сбросить категорию", { exact: true });
    await expect(reset).toBeDisabled();
    await page.locator('input[type="file"]').setInputFiles({
        name: "Ocean.json", mimeType: "application/json",
        buffer: Buffer.from(JSON.stringify({ name: "Ocean", colors: { "editor.background": "#123456" } })),
    });
    const theme = page.getByLabel("Тема оболочки");
    await expect(theme).not.toHaveValue("system");
    await page.getByLabel("Тема редактора").selectOption("vs");
    await page.getByLabel("Плотность").selectOption("comfortable");
    await page.getByRole("switch", { name: "Уменьшить движение" }).click();
    await reset.click();
    await page.getByText("Сбросить", { exact: true }).click();
    await expect(theme).toHaveValue("system");
    await expect(page.getByLabel("Тема редактора")).toHaveValue("");
    await expect(page.getByLabel("Плотность")).toHaveValue("compact");
    await expect(page.getByRole("switch")).not.toBeChecked();
    await expect(theme.locator("option", { hasText: "Ocean" })).toHaveCount(1);
    await expect(reset).toBeDisabled();
});

test("cancel restores the baseline and header close requires explicit discard", async ({ page }) => {
    await page.goto("/tests/browser/");
    await page.getByText("Open").click();
    await page.getByText("Аудио", { exact: true }).click();
    const endpoint = page.locator("#audio-Endpoint");
    await endpoint.fill("draft");
    await page.getByText("Отмена").click();
    await expect(endpoint).toHaveValue("");
    await endpoint.fill("draft");
    await page.getByLabel("Закрыть «Настройки»").click();
    await page.getByText("Отбросить изменения", { exact: true }).click();
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await page.getByText("Open").click();
    await page.getByText("Аудио", { exact: true }).click();
    await expect(endpoint).toHaveValue("");
});

test("AI provider, account and model survive reload and are checked against the available catalog", async ({ page }) => {
    await page.goto("/tests/browser/");
    const show = async () => {
        await page.getByText("Open", { exact: true }).click();
        await page.getByText("AI-ассистент", { exact: true }).click();
    };
    const select = id => page.locator(`[data-setting="${id}"] select`);
    await show();
    await select("account").selectOption("second");
    await select("model").selectOption("other");
    await page.reload();
    await show();
    await expect(select("account")).toHaveValue("second");
    await expect(select("model")).toHaveValue("other");
    await select("provider").selectOption("api");
    await page.reload();
    await show();
    await expect(select("provider")).toHaveValue("api");
});

test("choice search reaches Graph, persists immediately and AI controls remain accessible", async ({ page }) => {
    await page.setViewportSize({ width: 480, height: 405 });
    await page.goto("/tests/browser/");
    await page.getByText("Open").click();
    const search = page.getByLabel("Поиск настроек");
    await search.fill("Входящие связи");
    await page.locator(".milo-settings-row button").first().click();
    const direction = page.getByLabel("Направление");
    await expect(direction).toBeFocused();
    await direction.selectOption("incoming");
    await expect.poll(() => page.evaluate(() => JSON.parse(localStorage.getItem("milo.graph.preferences"))?.direction)).toBe("incoming");
    await page.getByText("AI-ассистент", { exact: true }).click();
    await expect(page.getByRole("combobox")).toHaveCount(3);
    await page.getByRole("combobox").last().scrollIntoViewIfNeeded();
    await expect(page.getByRole("combobox").last()).toBeInViewport();
    await page.getByText("Граф", { exact: true }).click();
    await expect(direction).toHaveValue("incoming");
    await page.reload();
    await page.getByText("Open", { exact: true }).click();
    await page.getByText("Граф", { exact: true }).click();
    await expect(direction).toHaveValue("incoming");
});
