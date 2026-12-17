import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

const read = (path) => readFileSync(new URL("../../" + path, import.meta.url), "utf8");

test("Pages primary sidebar uses shared navigation and persists host state", () => {
    const sidebar = read("plugins/pages/frontend/src/sidebar.svelte");
    const app = read("plugins/pages/frontend/src/app.svelte");
    for (const component of [
        "PrimarySidebar",
        "SidebarSection",
        "SidebarMenu",
        "NavigationItem",
        "SidebarIconAction",
    ]) {
        assert.ok(sidebar.includes("<" + component));
    }
    assert.doesNotMatch(sidebar, /<details|shortcut-title|shortcut-item/);
    assert.match(sidebar, /sidebarStateJSON\(/);
    assert.match(sidebar, /createSidebarScroll\(saved\.scrollTop\)/);
    assert.match(app, /presentation=\{\{ initial: bridge\.surfaceState, save: bridge\.setSurfaceState \}\}/);
});

test("Page tree exposes a shared quick-create action alongside overflow", () => {
    const tree = read("plugins/pages/frontend/src/page-tree.svelte");
    const sidebar = read("plugins/pages/frontend/src/sidebar.svelte");
    assert.match(tree, /<SidebarIconAction action=\{addChild\(entry\)\}/);
    assert.match(tree, /actionPolicy="overflow"/);
    assert.match(tree, /actionItems=\{getActions\(entry\)\}/);
    const actions = read("plugins/pages/frontend/src/page-actions.ts");
    assert.match(actions, /client\.setPageOptions/);
    assert.match(actions, /client\.createTreeEntry\("page", parent, title, pending\.id\)/);
    assert.match(actions, /pending\.committed/);
    assert.match(sidebar, /await revealEntry\(id\)/);
});
