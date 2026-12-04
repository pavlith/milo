import assert from "node:assert/strict";
import { test } from "node:test";
import { get } from "svelte/store";
import { createWorkbenchRuntime } from "@milo-platform/workbench/shared/runtime";
import { createEditorNavigation } from "@milo-platform/workbench/shared/navigation";
import { rankWorkbenchActions, registerWorkbenchSearch } from "@milo-platform/workbench/shared/search";
import { actionIDs, workbenchOwner } from "@milo-platform/workbench/actions/ids";

const owner = "test.mobile";
const id = owner + ".details";
const create = () => createWorkbenchRuntime({
    context: () => ({ layer: "workbench", flags: ["workbench"] }),
    report() {},
});
const delay = () => new Promise((resolve) => setTimeout(resolve, 0));

test("shared search opens and focuses a registered resource without desktop UI", async () => {
    const runtime = create();
    runtime.contributions.register(owner, "editor", { id, title: "Runtime details", kind: "singleton" },
        { load: async () => ({ default: () => {} }) });
    let focused = 0;
    const navigation = createEditorNavigation(runtime.manager, undefined, () => focused++);
    runtime.contributions.activate(workbenchOwner, navigation.register);
    registerWorkbenchSearch(runtime.contributions, () => runtime.actions.list(),
        () => runtime.registry.listChoices(), () => runtime.manager.state, () => (key) => key);
    let groups = [];
    const session = runtime.createSearchSession((update) => groups = update);
    session.query("runtime", get(runtime.searches), "editors");
    await delay();
    const result = groups.flatMap((group) => group.results)[0];
    assert.equal(result.action.id, actionIDs.openEditor);
    assert.equal(await runtime.actions.invoke(result.action, result.owner), true);
    const [tab] = runtime.manager.focusedGroup.tabs;
    assert.equal(tab.editorTypeId, id);
    session.query("runtime", get(runtime.searches), "editors");
    await delay();
    const openResult = groups.flatMap((group) => group.results)[0];
    assert.equal(openResult.action.id, actionIDs.focusTab);
    assert.equal(await runtime.actions.invoke(openResult.action, openResult.owner), true);
    assert.equal(focused, 2);
    assert.equal(await runtime.manager.close(tab.groupId, "self", tab.id), true);
    assert.deepEqual(runtime.manager.focusedGroup.tabs, []);
    await runtime.lifetime.dispose();
});

test("shared action ranking preserves caller ownership and excludes hidden commands", () => {
    const runtime = create();
    runtime.contributions.activate(owner, (add) => {
        add("action", { id: owner + ".probe", title: "Probe connection", delegates: [workbenchOwner] }, { run() {} });
        add("action", { id: owner + ".private", title: "Probe private" }, { run() {} });
        add("action", { id: owner + ".hidden", title: "Probe hidden", listed: false }, { run() {} });
    });
    const results = rankWorkbenchActions(runtime.actions, runtime.actions.list(), (key) => key, ["probe"], workbenchOwner);
    assert.deepEqual(results.map((item) => item.id), [owner + ".probe"]);
});

test("runtime-bound search cannot publish or restart after terminal unmount", async () => {
    const runtime = create();
    let signal;
    runtime.contributions.register(owner, "searchProvider", {
        id: owner + ".search", label: "Search", limit: 1, timeoutMS: 1000,
    }, { query: (_query, _limit, request) => {
        signal = request;
        return new Promise((resolve) => request.addEventListener("abort", () => resolve([]), { once: true }));
    } });
    let updates = 0;
    const providers = get(runtime.searches);
    const session = runtime.createSearchSession(() => updates++);
    session.query("first", providers);
    const before = updates;
    await runtime.lifetime.dispose();
    assert.equal(signal.aborted, true);
    session.query("second", providers);
    await delay();
    assert.equal(updates, before);
});
