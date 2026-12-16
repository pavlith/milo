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

test("the sidebar projects contextual views from the contribution registry without eager loading", async () => {
    const { sidebarViews, loadViewState, saveViewState } = await import("@milo-platform/workbench/components/sidebar-views");
    const registry = createRegistry();
    let loaded = 0;
    const dispose = registry.register(owner, "view", {
        id: id("inspector"), title, kind: "custom", region: "secondary",
    }, {
        load: async () => { loaded++; return { default: component }; },
        when: ({ location, actionContext }) => location === "secondary" && actionContext.flags.includes("editor"),
    });
    const views = get(registry.views);
    assert.deepEqual(sidebarViews(views, registry.actions.context()), []);
    assert.deepEqual(sidebarViews(views, { layer: "workbench", flags: ["workbench", "editor"] }), views);
    assert.equal(loaded, 0);
    assert.equal(await dispose(), true);
    assert.deepEqual(get(registry.views), []);

    const values = new Map();
    const storage = {
        getItem: (key) => values.get(key) ?? null,
        setItem: (key, value) => values.set(key, value),
        removeItem: (key) => values.delete(key),
    };
    saveViewState(storage, { collapsed: new Set([id("inspector"), "invalid id", 42]) });
    assert.deepEqual(loadViewState(storage).collapsed, new Set([id("inspector")]));
    saveViewState(storage, { collapsed: new Set() });
    assert.equal(values.size, 0);
});
