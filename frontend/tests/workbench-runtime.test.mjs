import assert from "node:assert/strict";
import { test } from "node:test";
import { createWorkbenchRuntime } from "../src/lib/workbench/shared/runtime.ts";

const options = () => ({
    context: () => ({ layer: "workbench", flags: ["workbench"] }),
    report: () => {},
});

test("shared runtime uses a single coherent registry graph and editor manager", () => {
    const runtime = createWorkbenchRuntime(options());
    assert.equal(runtime.contributions.actions, runtime.actions);
    assert.equal(runtime.contributions.searches, runtime.searches);
    assert.equal(runtime.contributions.editors, runtime.registry);
    assert.equal(runtime.manager.registry, runtime.registry);
    assert.equal(runtime.manager.state.groups.length, 1);
    assert.deepEqual(runtime.manager.state.groups[0].tabs, []);
    assert.deepEqual(runtime.actions.list(), []);
});

test("shell editor types are registered before workspace restoration", async () => {
    const owner = "test.shell";
    const id = owner + ".welcome";
    let dispose;
    const runtime = createWorkbenchRuntime({
        ...options(),
        registerEditors(contributions) {
            dispose = contributions.register(owner, "editor",
                { id, title: "Welcome", kind: "singleton" },
                { load: async () => ({ default: () => {} }) });
        },
        loadWorkspace(registry) {
            assert.ok(registry.get(id));
            return { groups: [{ id: "main", tabs: [], activeId: null }], focusedGroupId: "main" };
        },
    });
    assert.ok(runtime.manager.open({ editorTypeId: id }));
    assert.equal(await dispose(), true);
    assert.deepEqual(runtime.manager.state.groups[0].tabs, []);
});

test("two shell instances isolate action ownership and cleanup", async () => {
    const desktop = createWorkbenchRuntime(options());
    const mobile = createWorkbenchRuntime(options());
    const owner = "test.shell";
    const id = owner + ".probe";
    let calls = 0;
    const release = mobile.contributions.register(owner, "action",
        { id, title: "Probe" }, { run: () => calls++ });
    assert.equal(desktop.actions.lookup(id), undefined);
    assert.equal(await mobile.actions.invoke({ id }, owner), true);
    assert.equal(calls, 1);
    assert.equal(await release(), true);
    assert.equal(mobile.actions.lookup(id), undefined);
});
