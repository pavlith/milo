import assert from "node:assert/strict";
import { test } from "node:test";
import { createWorkbenchRuntime } from "@milo-platform/workbench/shared/runtime";
import { createWorkbenchRuntime as packagedRuntime, EditorManager } from "@milo-platform/workbench";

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


test("terminal lifetime releases shell resources once in reverse order and aborts first", async () => {
    const runtime = createWorkbenchRuntime(options());
    const order = [];
    runtime.lifetime.add(() => { order.push("first"); });
    runtime.lifetime.add(async () => { assert.equal(runtime.lifetime.signal.aborted, true); order.push("second"); });
    const first = runtime.lifetime.dispose();
    assert.equal(first, runtime.lifetime.dispose());
    await first;
    assert.deepEqual(order, ["second", "first"]);
    runtime.lifetime.add(() => { order.push("late"); });
    assert.deepEqual(order, ["second", "first", "late"]);
});

test("terminal unmount releases contributions and editor sessions without changing owner deactivation safeguards", async () => {
    const owner = "test.shell";
    let dirty;
    let disposed = 0;
    const runtime = createWorkbenchRuntime({
        ...options(),
        editorFeedback: { confirm: async () => "cancel", failed() {} },
    });
    runtime.contributions.activate(owner, (add) => {
        add("editor", { id: owner + ".editor", title: "Editor", kind: "singleton" }, {
            load: async () => ({ default: () => {} }),
            createSession: (_input, onChange) => {
                dirty = onChange;
                return { dispose: () => disposed++ };
            },
        });
        add("action", { id: owner + ".run", title: "Run" }, { run() {} });
        add("searchProvider", { id: owner + ".search", label: "Search", limit: 1, timeoutMS: 100 }, { query: () => [] });
    });
    const tab = runtime.manager.open({ editorTypeId: owner + ".editor" });
    runtime.manager.context(tab.id);
    dirty(true);
    assert.equal(await runtime.contributions.removeOwner(owner), false);
    assert.equal(disposed, 0);
    assert.ok(runtime.actions.lookup(owner + ".run"));
    await runtime.lifetime.dispose();
    assert.equal(disposed, 1);
    assert.equal(runtime.actions.lookup(owner + ".run"), undefined);
    assert.equal(runtime.searches.lookup(owner + ".search"), undefined);
    assert.equal(runtime.registry.get(owner + ".editor"), undefined);
    assert.throws(() => runtime.contributions.activate(owner, () => {}), /Unavailable/);
    assert.equal(runtime.manager.open({ editorTypeId: owner + ".editor" }), undefined);
    await runtime.lifetime.dispose();
    assert.equal(disposed, 1);
});

test("unmount cancels an active action through its registration lifetime", async () => {
    const runtime = createWorkbenchRuntime(options());
    const owner = "test.shell";
    let signal;
    runtime.contributions.register(owner, "action", { id: owner + ".run", title: "Run" }, {
        run: (_args, lifetime) => {
            signal = lifetime;
            return new Promise((resolve) => lifetime.addEventListener("abort", resolve, { once: true }));
        },
    });
    const running = runtime.actions.invoke({ id: owner + ".run" }, owner);
    assert.ok(signal);
    await runtime.lifetime.dispose();
    assert.equal(signal.aborted, true);
    assert.equal(await running, false);
});

test("host compatibility entrypoint uses the packaged runtime and editor manager", async () => {
    assert.equal(createWorkbenchRuntime, packagedRuntime);
    const runtime = createWorkbenchRuntime(options());
    assert.ok(runtime.manager instanceof EditorManager);
    await runtime.lifetime.dispose();
});
