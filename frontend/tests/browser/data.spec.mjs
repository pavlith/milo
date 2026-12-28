import { expect, test } from "@playwright/test";

test("Data Explorer sends typed conditions and bounds a monthly calendar query", async ({ page }) => {
    await page.clock.setFixedTime(new Date("2026-03-15T12:00:00Z"));
    await page.goto("/tests/browser/?data");
    await page.getByText("Find", { exact: true }).click();
    await page.getByLabel("Field", { exact: true }).selectOption("title");
    await page.getByLabel("Comparison").selectOption("contains");
    await page.locator("details input[type=text]").last().fill("Launch");
    await page.getByRole("button", { name: "Add condition", exact: true }).click();
    await page.getByRole("button", { name: "Apply", exact: true }).click();
    const filter = { op: "contains", fieldId: "title", value: "Launch" };
    await expect.poll(() => page.evaluate(() => window.explorerQuery.filter)).toEqual(filter);

    await page.getByLabel("Views", { exact: true }).nth(1).selectOption("calendar");
    await page.getByLabel("Choose a date field").selectOption("date");
    await expect(page.getByText("March 2026")).toBeVisible();
    await expect(page.getByRole("button", { name: "Launch", exact: true })).toBeVisible();
    await expect.poll(() => page.evaluate(() => window.explorerQuery.filter)).toEqual({
        op: "and", children: [
            filter,
            { op: "gte", fieldId: "date", value: "2026-03-01" },
            { op: "lt", fieldId: "date", value: "2026-04-01" },
        ],
    });
    await page.getByRole("button", { name: "Next", exact: true }).first().click();
    await expect(page.getByText("April 2026")).toBeVisible();
    await expect(page.getByRole("button", { name: "Launch", exact: true })).toHaveCount(0);
    await expect.poll(() => page.evaluate(() => window.explorerQuery.filter.children[1].value)).toBe("2026-04-01");
});
