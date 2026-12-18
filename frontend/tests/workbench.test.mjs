import assert from "node:assert/strict";
import { test } from "node:test";
import { EditorRegistry } from "@milo-platform/workbench/editors/registry";
import { restoreWorkbench, workspacePersistence, workbenchStorageKey } from "@milo-platform/workbench/state";
import { EditorManager } from "@milo-platform/workbench/editors/manager";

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


test("workspace persistence coalesces changes, ignores transient state and flushes before close", (t) => {
    t.mock.timers.enable({ apis: ["setTimeout"] });
    const registry = new EditorRegistry();
    const id = "test.start";
    registry.register({ id, ownerId: "test", title: "Start", kind: "singleton", restore: true, load: async () => ({}) });
    const manager = new EditorManager(registry);
    const writes = [];
    let stored = null;
    const persistence = workspacePersistence(registry, {
        getItem: () => stored,
        setItem: (key, value) => { assert.equal(key, workbenchStorageKey); stored = value; writes.push(value); },
    });
    t.after(() => persistence.dispose());
    persistence.schedule(manager.state);
    manager.open({ editorTypeId: id });
    persistence.schedule(manager.state);
    t.mock.timers.tick(249);
    assert.equal(writes.length, 0);
    t.mock.timers.tick(1);
    assert.equal(writes.length, 1);
    const saved = JSON.parse(stored);
    assert.equal(saved.editor.groups[0].tabs[0].editorTypeId, id);
    persistence.schedule({ ...manager.state, maximizedGroupId: manager.state.focusedGroupId });
    t.mock.timers.tick(250);
    assert.equal(writes.length, 1);
    manager.split("horizontal");
    persistence.schedule(manager.state);
    persistence.flush(manager.state);
    assert.equal(writes.length, 2);
    t.mock.timers.tick(1000);
    assert.equal(writes.length, 2);
    const reopened = workspacePersistence(registry, { getItem: () => stored, setItem: () => assert.fail("duplicate write") });
    reopened.flush(manager.state);
});

test("workspace persistence retries a failed write and disposes pending saves", (t) => {
    t.mock.timers.enable({ apis: ["setTimeout"] });
    const registry = new EditorRegistry();
    const manager = new EditorManager(registry);
    let attempts = 0;
    const persistence = workspacePersistence(registry, {
        getItem: () => null,
        setItem: () => { if (++attempts === 1) throw Error("temporarily unavailable"); },
    });
    persistence.flush(manager.state);
    persistence.schedule(manager.state);
    persistence.dispose();
    assert.equal(attempts, 2);
    t.mock.timers.tick(1000);
    assert.equal(attempts, 2);
});
