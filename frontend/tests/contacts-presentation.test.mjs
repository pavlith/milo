import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { directoryState } from "../../plugins/contact/shared/navigation-state.ts";

const read = (path) => readFileSync(new URL("../../" + path, import.meta.url), "utf8");

test("desktop Contacts restores local search and sort only in the same directory scope", () => {
    const group = "00000000-0000-4000-8000-000000000001";
    for (const [section, scope] of [
        ["all", {}], ["persons", { kind: "person" }], ["organizations", { kind: "organization" }],
        ["favorites", { favorite: true }], ["group:" + group, { group }],
    ]) {
        const restored = directoryState(section, false, JSON.stringify({ section, search: "alex@example.com", sort: "reverse" }));
        assert.equal(restored.layout, "table");
        assert.equal(restored.view.search, "alex@example.com");
        assert.equal(restored.view.sort, "reverse");
        for (const [key, value] of Object.entries(scope)) assert.equal(restored.view[key], value);
    }
    const saved = JSON.stringify({ section: "all", search: "x".repeat(220), sort: "updated" });
    assert.equal(directoryState("all", false, saved).view.search.length, 192);
    assert.equal(directoryState("organizations", false, saved).view.search, "");
    assert.equal(directoryState("organizations", false, saved).view.sort, "name");
    assert.equal(directoryState("all", true, saved).view.search.length, 64);
});

test("desktop collection keeps filter and view controls in its native table header even without rows", () => {
    const contacts = read("plugins/contact/shared/contact-list.svelte");
    assert.match(contacts, /\{#if desktopTable\}\s*<DataTable/);
    assert.match(contacts, /header: directoryActions/);
    assert.match(contacts, /scroll=\{false\} sticky/);
    assert.match(contacts, /feedbackAfter=\{desktopTable\}/);
    assert.match(contacts, /sort=\{tableSort\} sortBy=/);
    const table = read("pkgs/view/src/collections/table/data-table.svelte");
    assert.match(table, /<th scope="col" class="control actions-control"/);
    assert.match(table, /\{@render actions\.header\(\)\}/);
    assert.match(table, /aria-sort=\{direction\}/);
    const css = read("plugins/contact/shared/contact.css");
    assert.match(css, /\.contact-compact-details > \.contact-compact-phone \{ display: block; \}/);
    assert.match(css, /\.contact-compact-details > \.contact-compact-email \{ display: block; \}/);
});

test("section disclosure uses a scoped caret animated from native expanded state", () => {
    const item = read("pkgs/ui/src/components/sidebar/navigation-item.svelte");
    assert.match(item, /aria-expanded=\{expanded\}/);
    assert.match(item, /<span class="disclosure" aria-hidden="true"><ChevronRight/);
    assert.match(item, /\.navigation-item\[aria-expanded="true"\] > \.disclosure \{ transform: rotate\(90deg\); \}/);
    assert.match(item, /transition: transform var\(--milo-motion-normal\)/);
    assert.match(item, /hidden=\{expanded === false\}/);
});
