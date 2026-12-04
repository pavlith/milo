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
