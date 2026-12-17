import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

const read = path => readFileSync(new URL("../../" + path, import.meta.url), "utf8");

test("Pages uses the shared document variant without changing compact consumers", () => {
    const editor = read("pkgs/editor/src/text-editor.svelte");
    const page = read("plugins/pages/frontend/src/editor.svelte");
    assert.match(editor, /variant = "compact"/);
    assert.match(editor, /class:document-surface=\{variant === "document"\}/);
    assert.match(editor, /variant === "compact" \|\| active\("table"\)/);
    assert.match(page, /<TextEditor variant="document"/);
    assert.match(page, /pendingConfirmation = "trash"/);
    assert.match(page, /role="status" title=\{t\("autosaveHint"\)\}/);
});
