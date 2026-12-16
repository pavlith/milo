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

test("desktop Contacts keeps directory controls above both table and list, even without rows", () => {
    const contacts = read("plugins/contact/shared/contact-list.svelte");
    assert.match(contacts, /\{#if desktopTable\}\s*<DataTable/);
    assert.match(contacts, /<DirectoryToolbar[^>]+search=\{searchControl\}[^>]+view=\{directoryOptions\}/);
    assert.doesNotMatch(contacts, /header: directoryActions/);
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

test("Contacts and Drive share directory tools while keeping provider settings outside the browser", () => {
    const contacts = read("plugins/contact/shared/contact-list.svelte");
    const drive = read("plugins/drive/frontend/src/cloud-browser.svelte");
    for (const source of [contacts, drive]) {
        assert.match(source, /<DirectoryToolbar\b/);
        assert.match(source, /<FilterPopover\b/);
        assert.match(source, /<FilterChips\b/);
        assert.match(source, /<SelectionToolbar\b/);
        assert.match(source, /selection=\{selectMode \?/);
    }
    assert.match(drive, /<DirectoryToolbar[^>]+search=\{searchControl\}/);
    assert.doesNotMatch(drive, /header: directoryControls/);
    assert.doesNotMatch(drive, /<ColumnManager\b|<ViewSelector\b/);
    assert.match(drive, /page: visiblePage/);
    assert.match(drive, /<SelectionCheckbox\b/);
    assert.match(read("plugins/contact/shared/contact-multi-select.svelte"), /<SelectionCheckbox\b/);
    assert.match(read("pkgs/view/src/collections/selection-toolbar/selection-checkbox.svelte"), /toggleSelection\(value, id, limit\)/);
    const sidebar = read("plugins/drive/frontend/src/sidebar.svelte");
    assert.doesNotMatch(sidebar, /openSettings\(|t\("connect"\)/);
});

test("Drive uses shared keyed grid, file presenter and accessible tree disclosure", () => {
    const browser = read("plugins/drive/frontend/src/cloud-browser.svelte");
    assert.match(browser, /<GridView items=\{rows\}/);
    assert.match(browser, /<GridTile selected=/);
    assert.match(browser, /<FilePresenter \{entry\}/);
    assert.match(read("plugins/drive/shared/directory.svelte"), /<FilePresenter \{entry\}/);
    assert.match(read("plugins/drive/shared/file-presenter.svelte"), /<EntityLabel name=\{entry.name\}/);
    const grid = read("pkgs/view/src/collections/grid/grid-view.svelte");
    assert.match(grid, /\{#each items as item \(keyOf\(item\)\)\}/);
    for (const path of ["plugins/drive/shared/folder-tree.svelte", "plugins/drive/frontend/src/sidebar.svelte"]) {
        assert.match(read(path), /<SidebarTreeItem\b/);
    }
    assert.match(read("pkgs/view/src/collections/tree/sidebar-tree-item.svelte"), /<TreeToggle expanded=/);
    assert.match(read("pkgs/view/src/collections/tree/tree-toggle.svelte"), /aria-expanded=\{expanded\}/);
    assert.match(read("plugins/drive/frontend/src/inspector.svelte"), /<PropertySection title=\{t\("details"\)\}/);
});

test("Drive explorer displays files as leaves while folder pickers remain folder-only", () => {
    const sidebar = read("plugins/drive/frontend/src/sidebar.svelte");
    const tree = read("plugins/drive/shared/folder-tree.svelte");
    const picker = read("plugins/drive/shared/folder-picker.svelte");
    const manifest = JSON.parse(read("plugins/drive/manifest.json"));
    assert.deepEqual(manifest.contributes.sidebarActions.map(({ action }) => action), ["pavlith.drive.new-folder", "pavlith.drive.upload-dialog"]);
    assert.match(sidebar, /\{drop\} files\s*\/>/);
    assert.match(tree, /files = false/);
    assert.match(tree, /folders: !files/);
    assert.match(tree, /canExpand=\{\(entry\) => entry.kind === "folder"\}/);
    assert.match(tree, /ondrop=\{drop && entry.kind === "folder"/);
    assert.doesNotMatch(picker, /\bfiles\s*\/>/);
    assert.match(sidebar, /selected = selectedID/);
    assert.match(sidebar, /event.key !== "F2" && event.key !== "Delete"/);
    assert.match(sidebar, /actionItems=\{storageActions\(root\)\}/);
    assert.match(sidebar, /overflowVisibility="hover-focus"/);
    assert.doesNotMatch(sidebar, /openSettings\(|t\("connect"\)/);
    assert.match(read("pkgs/view/src/collections/tree/tree-view.svelte"), /\{#if expandable\}/);
});

test("explorer disclosure slot does not collide with the native HTML prefix attribute", () => {
    const nav = read("pkgs/ui/src/components/sidebar/navigation-item.svelte");
    assert.match(nav, /leadingControl\?: Snippet/);
    assert.doesNotMatch(nav, /prefix\?: Snippet/);
    for (const path of ["plugins/drive/shared/folder-tree.svelte", "plugins/drive/frontend/src/sidebar.svelte"]) {
        assert.match(read(path), /<SidebarTreeItem\b/);
        assert.doesNotMatch(read(path), /\{#snippet prefix\(\)\}/);
    }
});
