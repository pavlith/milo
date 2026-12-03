import assert from "node:assert/strict";
import { test } from "node:test";
import { EditorRegistry } from "../src/lib/editors/registry.ts";
import { restoreWorkbench } from "../src/lib/state.ts";

test("unsupported versions and invalid editor state open the default workspace", () => {
    const registry = new EditorRegistry();
    const id = "test.start";
    registry.register({ id, ownerId: "test", title: "Start", kind: "singleton", load: async () => ({}) });
    const saved = { groups: [{ id: "stored", tabs: [] }] };
    for (const input of [
        null,
        { version: 1, editor: saved },
        { version: 2, editor: saved },
        { version: 3, editor: {} },
    ]) {
        const workspace = restoreWorkbench(input, registry, { editorTypeId: id });
        assert.equal(workspace.groups.length, 1);
        assert.equal(workspace.groups[0].tabs[0].editorTypeId, id);
    }
    assert.equal(
        restoreWorkbench({ version: 3, editor: saved }, registry, { editorTypeId: id }).focusedGroupId,
        "stored"
    );
});
