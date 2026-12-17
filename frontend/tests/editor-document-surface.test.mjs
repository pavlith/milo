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

test("document slash commands expose descriptive rows without a second command registry", () => {
    const editor = read("pkgs/editor/src/text-editor.svelte");
    const page = read("plugins/pages/frontend/src/editor.svelte");
    assert.match(editor, /slashDescriptions\?\.\[id\]/);
    assert.match(editor, /class="slash-command-icon"/);
    assert.match(page, /\{slashDescriptions\}/);
    const en = JSON.parse(read("plugins/pages/locale/en.json"));
    const ru = JSON.parse(read("plugins/pages/locale/ru.json"));
    const keys = Object.keys(en).filter(key => key.startsWith("slashHint"));
    assert.equal(keys.length, 22);
    for (const key of keys) assert.ok(ru[key]);
});
