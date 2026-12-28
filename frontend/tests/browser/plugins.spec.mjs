import { existsSync, readFileSync } from "node:fs";
import { expect, test } from "@playwright/test";

for (const [name, initial, input, destination] of [
    ["drive", "transfers", '[data-setting="download-folder"] input', "layout"],
    ["contact", "carddav", 'input[name="username"]', "vcard-export"],
    ["mail", "add", 'input[name="address"]', "density"],
    ["mail", "smtp", 'details[open] form input[maxlength="253"]', "density"],
]) {
    const scenario = initial === "smtp" ? "clears dirty state after reverting edits" : "retains its draft across sections and Escape";
    test(`${name} ${initial} ${scenario}`, async ({ page }) => {
        const folder = `../plugins/${name}/dist/package`;
        const path = folder + "/frontend/index.html";
        test.skip(!existsSync(path), `Build task ${name}:package before testing the iframe`);
        const manifest = JSON.parse(readFileSync(folder + "/manifest.json", "utf8"));
        const [entry] = manifest.contributes.settingsPages;
        await page.addInitScript(page => { window.pluginPage = page; },
            { id: entry.id, title: entry.title, sections: entry.settingsSections, owner: manifest.id });
        if (initial === "smtp") await page.addInitScript(() => { window.smtpTest = true; });
        await page.route("**/fixture-plugin.html", route => route.fulfill({ path }));
        await page.setViewportSize({ width: 495, height: 525 });
        await page.goto("/tests/browser/");
        const opener = page.getByText("Search", { exact: true });
        await opener.click();
        await page.locator("input:visible").fill(entry.id + "." + initial);
        await page.getByRole("option").first().click();
        const search = page.getByLabel("Поиск настроек");
        async function navigate(id) {
            await search.fill(entry.id + "." + id);
            await page.locator(".milo-settings-row:visible button").first().click();
        }
        const frame = page.frameLocator("iframe");
        const draft = frame.locator(input);
        if (initial === "smtp") {
            await expect(draft).toHaveValue("smtp.example.org");
            await draft.fill("draft");
            await draft.press("Escape");
            await expect(page.getByRole("alertdialog")).toBeVisible();
            await page.getByRole("alertdialog").getByText("Отмена").click();
            await draft.fill("smtp.example.org");
            await page.keyboard.press("Escape");
            await expect(opener).toBeFocused();
            return;
        }
        await draft.fill("draft");
        await navigate(destination);
        const target = frame.locator(`[data-setting="${destination}"] :focus`);
        await expect(target).toBeInViewport();
        await expect(draft).toHaveValue("draft");
        await target.press("Escape");
        await expect(page.getByRole("alertdialog")).toBeVisible();
        await page.getByRole("alertdialog").getByText("Отмена").click();
        await page.getByRole("button", { name: "Общие", exact: true }).click();
        await navigate(initial);
        await expect(draft).toHaveValue("draft");
    });
}
