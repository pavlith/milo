import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import test from "node:test";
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
