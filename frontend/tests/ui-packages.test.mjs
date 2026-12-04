import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

const read = (path) => readFileSync(new URL("../../" + path, import.meta.url), "utf8");

test("portable SDK entrypoints delegate to shared components", () => {
    for (const component of ["button", "avatar", "search-input", "segmented"]) {
        assert.ok(read("sdk/typescript/ui/" + component + ".svelte").includes("@milo-platform/ui/portable/" + component + ".svelte"));
        assert.ok(read("pkgs/ui/portable/" + component + ".svelte").includes("$props()"));
    }
    assert.match(read("sdk/typescript/ui/styles.css"), /@milo-platform\/ui\/portable\/styles\.css/);
    assert.match(read("sdk/typescript/settings.css"), /@milo-platform\/ui\/settings\.css/);
});

test("host theme is sourced from the shared package", () => {
    assert.match(read("frontend/src/main.css"), /@milo-platform\/theme\/styles\.css/);
    assert.doesNotMatch(read("frontend/src/main.css"), /--background\s*:/);
    assert.match(read("pkgs/theme/tokens.css"), /--background:\s*#ffffff/);
    assert.match(read("pkgs/theme/tokens.css"), /\.dark\s*\{/);
    assert.match(read("pkgs/theme/styles.css"), /@theme inline/);
});

test("shared shadcn groups have package exports and compatibility entrypoints", () => {
    const manifest = JSON.parse(read("pkgs/ui/package.json"));
    for (const group of ["alert-dialog","button","command","context-menu","dialog","dropdown-menu","input","input-group","menubar","popover","progress","resizable","sidebar","sonner","switch","tabs","tooltip"]) {
        assert.equal(manifest.exports["./" + group], "./shadcn/" + group + "/index.ts");
        assert.match(read("frontend/src/lib/components/ui/" + group + "/index.ts"), /@milo-platform\/ui\//);
        assert.ok(read("pkgs/ui/shadcn/" + group + "/index.ts").length > 0);
    }
    assert.match(read("frontend/src/main.css"), /@source "\.\.\/\.\.\/pkgs\/ui\/shadcn"/);
});

test("localized UI depends on shared labels rather than host translation imports", () => {
    for (const component of ["dialog/dialog-content.svelte", "command/command-dialog.svelte", "sonner/sonner.svelte"]) {
        const source = read("pkgs/ui/shadcn/" + component);
        assert.match(source, /useUILabels/);
        assert.doesNotMatch(source, /\$lib\//);
    }
    for (const shell of ["frontend/src/app.svelte", "frontend/src/lib/workbench/mobile/shell.svelte"]) {
        assert.match(read(shell), /provideWorkbenchUILabels\(\)/);
    }
});
