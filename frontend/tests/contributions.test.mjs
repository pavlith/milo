import assert from "node:assert/strict";
import test from "node:test";
import { get } from "svelte/store";
import { ContributionRegistry } from "@milo-platform/workbench/contributions";
import { EditorManager } from "@milo-platform/workbench/editors/manager";
import { ActionRegistry } from "@milo-platform/workbench/actions/registry";
import { SearchRegistry } from "@milo-platform/workbench/search/registry";

const owner = "fixture.module";
const id = (name) => owner + "." + name;
const title = "Fixture";
const component = () => {};
const load = async () => ({ default: component });
const action = { id: id("run") };

function createRegistry() {
    return new ContributionRegistry(
        new ActionRegistry(
            () => ({ layer: "workbench", flags: ["workbench"] }),
            () => {}
        ),
        new SearchRegistry()
    );
}

function activateFixture(registry, run = () => {}) {
    return registry.activate(owner, (add) => {
        add("settingsPage", { id: id("settings"), title, pluginName: title }, { load });
        add("activity", { id: id("activity"), title }, {});
        add("view", { id: id("view"), title, kind: "navigation", activity: id("activity"), action }, {});
        add("editor", { id: id("editor"), title, kind: "singleton" }, { load });
        add("menu", { id: id("menu"), kind: "section", label: title }, {});
        add("menu", { id: id("item"), parent: id("menu"), kind: "item", action: action.id }, {});
        add("headerAction", { id: id("header"), title, action }, {});
        add("panel", { id: id("panel"), title }, { load });
        add("statusItem", { id: id("status"), title }, { component });
        add("action", { id: action.id, title }, { run });
        add("searchProvider", { id: id("search"), label: title, limit: 1, timeoutMS: 100 }, { query: () => [] });
    });
}

test("a trusted fixture registers each contribution and owner cleanup releases only its entries", async () => {
    const registry = createRegistry();
    const updates = [];
    const unsubscribe = registry.panels.subscribe((items) => updates.push(items.map(({ id }) => id)));
    const otherOwner = "fixture.module.other";
    registry.register(otherOwner, "panel", { id: otherOwner + ".panel", title, order: -1 }, { load });
    registry.register(otherOwner, "action", { id: otherOwner + ".run", title }, { run() {} });
    let calls = 0;
    const dispose = activateFixture(registry, () => calls++);

    assert.deepEqual(updates.at(-1), [otherOwner + ".panel", id("panel")]);
    assert.equal(get(registry.settingsPages)[0].id, id("settings"));
    assert.equal(get(registry.activities)[0].id, id("activity"));
    assert.deepEqual(get(registry.views)[0].action, action);
    const editor = registry.editors.get(id("editor"));
    assert.equal(await registry.editors.resolveRenderer(editor), component);
    assert.equal(registry.editors.listChoices()[0].id, id("editor"));
    assert.equal(get(registry.menus).get(id("menu"))[0].action, action.id);
    assert.equal(get(registry.headerActions)[0].id, id("header"));
    assert.equal(get(registry.statusItems)[0].id, id("status"));
    assert.equal(registry.searches.lookup(id("search")).owner, owner);
    assert.equal(await registry.actions.invoke(action, owner), true);
    assert.equal(calls, 1);

    assert.equal(await registry.removeOwner(owner), true);
    assert.deepEqual(updates.at(-1), [otherOwner + ".panel"]);
    assert.deepEqual(get(registry.settingsPages), []);
    assert.deepEqual(get(registry.activities), []);
    assert.deepEqual(get(registry.views), []);
    assert.deepEqual(registry.editors.listChoices(), []);
    assert.equal(registry.editors.get(id("editor")), undefined);
    assert.equal(get(registry.menus).size, 0);
    assert.deepEqual(get(registry.headerActions), []);
    assert.deepEqual(get(registry.statusItems), []);
    assert.equal(registry.actions.lookup(action.id), undefined);
    assert.equal(registry.searches.lookup(id("search")), undefined);
    assert.ok(registry.actions.lookup(otherOwner + ".run"));

    const replacement = activateFixture(registry);
    assert.equal(await dispose(), true);
    assert.ok(registry.editors.get(id("editor")));
    assert.equal(await replacement(), true);
    assert.equal(registry.editors.get(id("editor")), undefined);
    unsubscribe();
});

test("duplicate or misnamespaced IDs roll back only the failed activation", () => {
    const registry = createRegistry();
    registry.register(owner, "panel", { id: id("existing"), title }, { load });
    const panel = get(registry.panels)[0];

    assert.throws(
        () =>
            registry.activate(owner, (add) => {
                add("action", { id: action.id, title }, { run() {} });
                add("view", { id: id("view"), title, kind: "custom", region: "secondary" }, { component });
                add("panel", { id: panel.id, title }, { load });
            }),
        /duplicate/i
    );
    assert.equal(registry.actions.lookup(action.id), undefined);
    assert.deepEqual(get(registry.views), []);
    assert.equal(get(registry.panels)[0], panel);
    assert.throws(
        () => registry.register(owner, "panel", { id: "another.owner.panel", title }, { load }),
        /namespaced/
    );
});

test("dirty editor cancellation keeps the owner active and individual disposal closes only its editor types", async () => {
    const registry = createRegistry();
    let decision = "cancel";
    let dirty;
    let disposed = 0;
    const manager = new EditorManager(registry.editors, undefined, { confirm: async () => decision });
    registry.bindEditorManager(manager);
    const dispose = registry.activate(owner, (add) => {
        add(
            "editor",
            { id: id("editor"), title, kind: "singleton" },
            {
                load,
                createSession: (_input, onChange) => {
                    dirty = onChange;
                    return { dispose: () => disposed++ };
                },
            }
        );
        add("action", { id: action.id, title }, { run() {} });
    });
    registry.register(owner, "editor", { id: id("sibling"), title, kind: "singleton" }, { load });
    const tab = manager.open({ editorTypeId: id("editor") });
    manager.context(tab.id);
    dirty(true);
    manager.pin(tab.id, true);
    const sibling = manager.open({ editorTypeId: id("sibling") });

    assert.equal(await registry.removeOwner(owner), false);
    assert.equal(manager.focusedGroup.tabs.find(({ id }) => id === tab.id).dirty, true);
    assert.ok(registry.actions.lookup(action.id));
    assert.equal(disposed, 0);

    decision = "discard";
    assert.equal(await dispose(), true);
    assert.deepEqual(
        manager.focusedGroup.tabs.map(({ id }) => id),
        [sibling.id]
    );
    assert.equal(disposed, 1);
    assert.equal(registry.actions.lookup(action.id), undefined);
    assert.equal(await registry.removeOwner(owner), true);
    assert.deepEqual(manager.focusedGroup.tabs, []);
});

test("settings pages sort by order and ID and roll back atomically", async () => {
    const registry = createRegistry();
    const meta = { title, pluginName: title };
    registry.register(owner, "settingsPage", { ...meta, id: id("z") }, { load });
    registry.register(owner, "settingsPage", { ...meta, id: id("a") }, { load });
    assert.throws(() => registry.activate(owner, (add) => {
        add("settingsPage", { ...meta, id: id("temporary"), order: -1 }, { load });
        add("settingsPage", { ...meta, id: id("z") }, { load });
    }), /duplicate/i);
    assert.deepEqual(get(registry.settingsPages).map(({ id }) => id), [id("a"), id("z")]);
    await registry.removeOwner(owner);
    assert.deepEqual(get(registry.settingsPages), []);
});

test("the sidebar projects contextual views without eager loading", async () => {
    const { sidebarLayout, defaultViewState } = await import("@milo-platform/workbench/components/sidebar-views");
    const registry = createRegistry();
    let loaded = 0;
    const dispose = registry.register(owner, "view", {
        id: id("inspector"), title, kind: "custom", region: "secondary",
    }, {
        load: async () => { loaded++; return { default: component }; },
        when: ({ location, actionContext }) => location === "secondary" && actionContext.flags.includes("editor"),
    });
    const views = get(registry.views);
    const state = defaultViewState();
    assert.deepEqual(sidebarLayout(views, [], state, registry.actions.context()).secondary, []);
    assert.deepEqual(sidebarLayout(views, [], state, { layer: "workbench", flags: ["workbench", "editor"] }).secondary, views);
    assert.equal(loaded, 0);
    assert.equal(await dispose(), true);
    assert.deepEqual(get(registry.views), []);
});

test("owner dialog protects dirty and saving forms during close and deactivation", async () => {
    const registry = createRegistry();
    const dialogID = id("editor-dialog");
    const dispose = registry.register(owner, "dialog", { id: dialogID, title }, { component });

    assert.equal(registry.openDialog("fixture.other", dialogID), false);
    assert.equal(registry.openDialog(owner, dialogID, "object"), true);
    assert.equal(registry.openDialog(owner, dialogID), false);
    const dialog = get(registry.activeDialog);
    assert.equal(dialog.props.resource, "object");

    dialog.props.setStatus(true, true);
    assert.equal(await registry.requestDialogClose(), false);
    assert.equal(await dispose(), false);
    dialog.props.setStatus(true, false);
    const closing = dispose();
    assert.equal(get(dialog.confirming), true);
    dialog.decide(false);
    assert.equal(await closing, false);
    assert.equal(get(registry.activeDialog), dialog);

    dialog.props.requestClose();
    assert.equal(get(dialog.confirming), true);
    const dropping = dispose();
    dialog.decide(true);
    assert.equal(await dropping, true);
    assert.equal(get(registry.activeDialog), undefined);
    assert.equal(registry.openDialog(owner, dialogID), false);
});

test("successful completion closes only its current dialog", () => {
    const registry = createRegistry();
    const dialogID = id("editor-dialog");
    registry.register(owner, "dialog", { id: dialogID, title }, { component });
    registry.openDialog(owner, dialogID);
    const first = get(registry.activeDialog);
    first.props.setStatus(true, true);
    first.props.complete();
    assert.equal(get(registry.activeDialog), undefined);
    registry.openDialog(owner, dialogID);
    const second = get(registry.activeDialog);
    first.props.complete();
    assert.equal(get(registry.activeDialog), second);
    registry.releaseOnUnmount();
    assert.equal(get(registry.activeDialog), undefined);
});

test("trusted editor handoff closes only the originating clean modal on success", async () => {
    const registry = new ContributionRegistry(
        new ActionRegistry(() => ({ layer: "modal", flags: ["modal"] }), () => {}),
        new SearchRegistry()
    );
    const dialogID = id("handoff-dialog");
    const editorAction = { id: id("handoff-editor") };
    const otherAction = { id: id("other") };
    let calls = 0;
    let reject = true;
    registry.activate(owner, (add) => {
        add("dialog", { id: dialogID, title }, { component });
        add("action", { id: editorAction.id, title, dialogHandoff: true }, {
            available: ({ layer }) => layer !== "modal",
            run: () => { calls++; if (reject) throw new Error("unavailable"); },
        });
        add("action", { id: otherAction.id, title }, { run: () => { throw new Error("must not dispatch"); } });
    });
    registry.openDialog(owner, dialogID);
    const dialog = get(registry.activeDialog);
    const signal = new AbortController().signal;
    assert.equal(await registry.actions.invoke(editorAction, owner), false);
    assert.equal(await registry.handoffDialog({}, editorAction, owner, signal), false);
    assert.equal(await registry.handoffDialog(dialog.props, otherAction, owner, signal), false);
    dialog.props.setStatus(true, false);
    assert.equal(await registry.handoffDialog(dialog.props, editorAction, owner, signal), false);
    dialog.props.setStatus(false, true);
    assert.equal(await registry.handoffDialog(dialog.props, editorAction, owner, signal), false);
    assert.equal(calls, 0);
    dialog.props.setStatus(false, false);
    assert.equal(await registry.handoffDialog(dialog.props, editorAction, owner, signal), false);
    assert.equal(get(registry.activeDialog), dialog);
    reject = false;
    // Svelte spreads the trusted callbacks into component props.
    assert.equal(await registry.handoffDialog({ ...dialog.props }, editorAction, owner, signal), true);
    assert.equal(dialog.handedOff, true);
    assert.equal(get(registry.activeDialog), undefined);
    assert.equal(calls, 2);
});

test("dialog editor handoff is single-flight and cannot close a different dialog", async () => {
    const registry = new ContributionRegistry(
        new ActionRegistry(() => ({ layer: "modal", flags: ["modal"] }), () => {}),
        new SearchRegistry()
    );
    const dialogID = id("handoff-source");
    const ref = { id: id("handoff-target") };
    let finish;
    let calls = 0;
    registry.activate(owner, (add) => {
        add("dialog", { id: dialogID, title }, { component });
        add("action", { id: ref.id, title, dialogHandoff: true }, {
            available: ({ layer }) => layer !== "modal",
            run: () => { calls++; return new Promise((resolve) => { finish = resolve; }); },
        });
    });
    registry.openDialog(owner, dialogID);
    const first = get(registry.activeDialog);
    const signal = new AbortController().signal;
    const pending = registry.handoffDialog({ ...first.props }, ref, owner, signal);
    assert.equal(await registry.handoffDialog(first.props, ref, owner, signal), false);
    assert.equal(await registry.requestDialogClose(), false);
    assert.equal(calls, 1);
    finish();
    assert.equal(await pending, true);
    assert.equal(get(registry.activeDialog), undefined);
    registry.openDialog(owner, dialogID);
    const second = get(registry.activeDialog);
    assert.equal(await registry.handoffDialog(first.props, ref, owner, signal), false);
    assert.equal(get(registry.activeDialog), second);
});
