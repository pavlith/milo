import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { paneDefaults, restoreWorkbench } from "@milo-platform/workbench/state";
import * as hostState from "../src/lib/state.ts";

const read = (path) => readFileSync(new URL("../../" + path, import.meta.url), "utf8");

test("workspace storage and pane defaults have one implementation", () => {
    assert.equal(hostState.paneDefaults, paneDefaults);
    assert.equal(hostState.restoreWorkbench, restoreWorkbench);
});

test("desktop and editor presentation use host-independent contracts", () => {
    for (const component of ["workbench-layout.svelte", "workbench-header.svelte", "left-sidebar.svelte", "editor-area/editor-area.svelte", "editor-area/editor-renderer.svelte"]) {
        const source = read("pkgs/workbench/components/" + component);
        assert.doesNotMatch(source, /\$lib\//);
        assert.match(source, /useWorkbenchPresentation/);
    }
    for (const shell of ["frontend/src/app.svelte", "frontend/src/lib/workbench/mobile/shell.svelte"]) {
        assert.match(read(shell), /provideWorkbenchPresentation\(\{/);
    }
});

test("command, panel and mobile presentation remain independent of native host imports", () => {
    for (const component of ["components/command.svelte", "components/app-menu.svelte", "components/panel.svelte", "components/status-bar.svelte", "mobile/components/app-bar.svelte", "mobile/components/bottom-navigation.svelte"]) {
        const source = read("pkgs/workbench/" + component);
        assert.doesNotMatch(source, /\$lib\//);
        assert.match(source, /useWorkbenchPresentation/);
    }
    const manifest = JSON.parse(read("pkgs/workbench/package.json"));
    assert.equal(manifest.exports["./mobile/components/*.svelte"], "./mobile/components/*.svelte");
    assert.equal(manifest.exports["./mobile/mobile.css"], "./mobile/mobile.css");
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
