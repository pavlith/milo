import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import test from "node:test";
import { splitHeaderActions } from "@milo-platform/workbench/components/header-actions";
const read = (path) => readFileSync(new URL("../../" + path, import.meta.url), "utf8");

test("desktop and editor presentation use host-independent contracts", () => {
    for (const component of ["workbench-layout.svelte", "workbench-header.svelte", "left-sidebar.svelte", "editor-area/editor-area.svelte", "editor-area/editor-renderer.svelte"]) {
        const source = readFileSync(new URL(import.meta.resolve("@milo-platform/workbench/components/" + component)), "utf8");
        assert.doesNotMatch(source, /\$lib\//);
        assert.match(source, /useWorkbenchPresentation/);
    }
    for (const shell of ["frontend/src/app.svelte", "frontend/src/lib/workbench/mobile/shell.svelte"]) {
        assert.match(read(shell), /provideWorkbenchPresentation\(\{/);
    }
});

test("command, panel and mobile presentation remain independent of native host imports", () => {
    for (const component of ["components/command.svelte", "components/app-menu.svelte", "components/panel.svelte", "components/status-bar.svelte", "mobile/components/app-bar.svelte", "mobile/components/bottom-navigation.svelte"]) {
        const source = readFileSync(new URL(import.meta.resolve("@milo-platform/workbench/" + component)), "utf8");
        assert.doesNotMatch(source, /\$lib\//);
        assert.match(source, /useWorkbenchPresentation/);
    }
    const manifest = JSON.parse(read("pkgs/workbench/package.json"));
    assert.equal(manifest.exports["./mobile/components/*.svelte"], "./src/mobile/components/*.svelte");
    assert.equal(manifest.exports["./mobile/mobile.css"], "./src/mobile/mobile.css");
});

test("host uses package exports instead of package-specific bundler aliases", () => {
    const vite = read("frontend/vite.config.ts");
    const tsconfig = read("frontend/tsconfig.json");
    assert.doesNotMatch(vite, /resolve\("\.\.\/pkgs\//);
    assert.doesNotMatch(tsconfig, /"\.\.\/pkgs\//);
    for (const component of ["app-menu.svelte", "workbench-layout.svelte", "command.svelte"]) {
        assert.ok(read("frontend/src/app.svelte").includes("@milo-platform/workbench/components/" + component));
    }
});


test("Workbench source layers retain compatible exports and a platform-neutral runtime", () => {
    const manifest = JSON.parse(read("pkgs/workbench/package.json"));
    for (const [entry, target] of Object.entries(manifest.exports)) {
        assert.match(target, /^\.\/src\/(runtime|desktop|mobile|shared)\//, entry);
    }
    for (const [entry, layer] of [
        ["", "runtime"], ["/actions/registry", "runtime"], ["/editors/manager", "runtime"],
        ["/shared/runtime", "runtime"], ["/components/workbench-layout.svelte", "desktop"],
        ["/components/context", "shared"], ["/components/contribution-content.svelte", "shared"],
        ["/mobile/components/app-bar.svelte", "mobile"], ["/mobile/navigation", "mobile"],
    ]) {
        assert.ok(import.meta.resolve("@milo-platform/workbench" + entry).includes("/src/" + layer + "/"), entry);
    }
    const runtime = new URL("../../pkgs/workbench/src/runtime/", import.meta.url);
    for (const file of readdirSync(runtime, { recursive: true, withFileTypes: true })) {
        if (!file.isFile()) continue;
        assert.match(file.name, /\.ts$/);
        const source = readFileSync(file.parentPath + "/" + file.name, "utf8");
        assert.doesNotMatch(source, /from\s+["'](?:@milo-platform\/workbench\/(?:components|mobile)\/|(?:\.\.\/)+(?:desktop|mobile|shared\/components)\/)/);
    }
});

test("header action overflow keeps registry order and text actions reachable at all widths", () => {
    const icon = () => {};
    const items = [{ id: "text" }, { id: "a", icon }, { id: "b", icon }, { id: "c", icon }];
    assert.deepEqual(splitHeaderActions(items, 959), { inline: [], overflow: items });
    const wide = splitHeaderActions(items, 960);
    assert.deepEqual(wide.inline, [items[1], items[2]]);
    assert.deepEqual(wide.overflow, [items[0], items[3]]);
    assert.deepEqual(splitHeaderActions(items, 0), { inline: [], overflow: items });
    assert.deepEqual(splitHeaderActions([], 1200), { inline: [], overflow: [] });
});

test("desktop shell shares non-wrapping chrome without replacing pane or menu contracts", () => {
    const root = "pkgs/workbench/src/desktop/components/";
    for (const component of ["workbench-header.svelte", "workbench-layout.svelte", "panel.svelte", "status-bar.svelte"]) {
        const source = read(root + component);
        assert.match(source, /@milo-platform\/ui\/toolbar/);
        assert.match(source, /<Toolbar variant="chrome"/);
    }
    const header = read(root + "workbench-header.svelte");
    assert.match(header, /data-header-control/);
    assert.match(header, /DropdownMenuContent/);
    assert.match(header, /actions\.invoke\(item\.action, item\.owner\)/);
    const layout = read(root + "workbench-layout.svelte");
    assert.match(layout, /<NavigationItem/);
    assert.match(layout, /selected=\{isActive\}/);
    assert.match(layout, /data-workbench-focus/);
    assert.match(layout, /<ResizablePaneGroup/);
    const panel = read(root + "panel.svelte");
    assert.match(panel, /use:attachToolbar=\{entry\}/);
    assert.match(panel, /<ShellAction/);
    assert.match(panel, /Tabs\.Root/);
    const status = read(root + "status-bar.svelte");
    assert.match(status, /use:horizontalScroll/);
    assert.match(status, /\{#each pinned as entry/);
    const toolbar = read("pkgs/ui/src/composites/toolbar/toolbar.svelte");
    assert.match(toolbar, /\.chrome\s*\{\s*flex-wrap:\s*nowrap/);
    const action = read("pkgs/workbench/src/shared/components/shell-action.svelte");
    assert.match(action, /aria-label=\{label\}/);
});
