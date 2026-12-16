import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { uniqueProviderKeys, selectionKey, toggleResourceSelection } from "../../pkgs/view/src/resources/selection.ts";

test("resource selection is scoped by provider, unique and bounded", () => {
    const a = { provider: "example.alpha/record", item: { id: "1", label: "A" } };
    const b = { provider: "example.beta/record", item: { id: "1", label: "B" } };
    assert.notEqual(selectionKey(a), selectionKey(b));
    assert.deepEqual(toggleResourceSelection([a], b, 2), [a, b]);
    assert.deepEqual(toggleResourceSelection([a], b, 1), [a]);
    assert.deepEqual(toggleResourceSelection([a, b], a, 2), [b]);
    assert.deepEqual(uniqueProviderKeys([a.provider, b.provider, a.provider]), [a.provider, b.provider]);
});

test("Documents and Tasks use the same resource picker without domain dependencies", () => {
    const read = path => readFileSync(new URL("../../" + path, import.meta.url), "utf8");
    for (const path of ["plugins/document/frontend/src/editor.svelte", "plugins/task/shared/task-relations.svelte"]) {
        const source = read(path);
        assert.match(source, /from "@milo-platform\/view\/resources"/);
        assert.match(source, /<ResourcePicker\b/);
        assert.doesNotMatch(source, /(?:pickerLabels|providerLabels)\s*=/);
        assert.match(source, /\.\.\.provider\.presentation/);
    }
    const picker = read("pkgs/view/src/resources/resource-picker.svelte");
    assert.doesNotMatch(picker, /@milo-platform\/plugin-ui|pavlith\./);
    assert.match(picker, /const results = paged/);
    assert.match(picker, /request\.abort\(\); results\.invalidate\(\)/);
    for (const picker of ["collection-picker", "relation-picker"]) {
        const source = read("plugins/document/frontend/src/" + picker + ".svelte");
        assert.match(source, /<ResourcePicker\b/);
        assert.match(source, /cursor: string, signal: AbortSignal/);
    }
});
