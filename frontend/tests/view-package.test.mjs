import assert from "node:assert/strict";
import test from "node:test";
import { readFileSync } from "node:fs";
import { latestRequest, mergePage, readPages } from "@milo-platform/view/pagination";
import { toggleSelection } from "@milo-platform/view/selection";
import { listDate, listDateFormatter } from "@milo-platform/view/dates";
import * as mailPagination from "../../plugins/mail/shared/pagination.ts";
import * as mailPresentation from "../../plugins/mail/shared/presentation.ts";

test("Mail delegates to the shared view primitives", () => {
    assert.equal(mailPagination.latestRequest, latestRequest);
    assert.equal(mailPagination.mergePage, mergePage);
    assert.equal(mailPagination.readPages, readPages);
    assert.equal(mailPresentation.listDateFormatter, listDateFormatter);
    assert.equal(mailPresentation.listDate, listDate);
});

test("bounded selection keeps order and never mutates its input", () => {
    const initial = [1, 2];
    assert.deepEqual(toggleSelection(initial, 3, 3), [1, 2, 3]);
    assert.deepEqual(toggleSelection(initial, 1, 2), [2]);
    assert.equal(toggleSelection(initial, 3, 2), initial);
    assert.deepEqual(initial, [1, 2]);
    assert.deepEqual(toggleSelection(["a"], "b", 2), ["a", "b"]);
    assert.deepEqual(toggleSelection([], 1, 0), []);
});

test("pagination preserves order, replaces overlapping keys and stops at the terminal cursor", async () => {
    const key = item => item.id;
    const items = [{ id: "a", value: 1 }, { id: "b", value: 2 }];
    assert.deepEqual(mergePage(items, [{ id: "a", value: 3 }], key), [{ id: "a", value: 3 }, { id: "b", value: 2 }]);
    let calls = 0;
    const result = await readPages(async () => { calls++; return { items, next: 0 }; }, 0, 3, key, () => true);
    assert.equal(calls, 1);
    assert.deepEqual(result, { items, next: 0 });
});

test("list dates preserve locale and reject invalid timestamps", () => {
    const now = new Date(2026, 11, 4, 12).getTime();
    const yesterday = new Date(2026, 11, 3, 12).getTime() / 1000;
    assert.equal(listDate("en", yesterday, now), "yesterday");
    assert.equal(listDate("ru", yesterday, now), "вчера");
    assert.equal(listDate("en", Infinity, now), "");
});

test("Mail and mobile Notifications consume keyed native lists from the view package", () => {
    const read = path => readFileSync(new URL("../../" + path, import.meta.url), "utf8");
    const manifest = JSON.parse(read("pkgs/view/package.json"));
    for (const component of ["list-view", "list-item", "empty-state"]) {
        assert.equal(manifest.exports["./" + component + ".svelte"], "./" + component + ".svelte");
    }
    const list = read("pkgs/view/list-view.svelte");
    assert.ok(list.includes("{#each items as item (keyOf(item))}"));
    assert.ok(list.includes("<ul {...attributes}>"));
    assert.ok(read("pkgs/view/list-item.svelte").includes("<li {...attributes}>"));
    for (const path of ["plugins/mail/shared/inbox.svelte", "frontend/src/lib/workbench/mobile/screens/notifications.svelte"]) {
        const source = read(path);
        assert.ok(source.includes("@milo-platform/view/list-view.svelte"));
        assert.ok(source.includes("@milo-platform/view/list-item.svelte"));
        assert.ok(source.includes("<ListView"));
        assert.ok(source.includes("<ListItem"));
    }
    assert.ok(read("plugins/mail/shared/inbox.svelte").includes("<EmptyState"));
});
