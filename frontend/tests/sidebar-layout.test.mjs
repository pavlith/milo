import assert from "node:assert/strict";
import test from "node:test";
import {
    activitySecondaryView, defaultViewState, loadViewState, moveSidebarView,
    reorderSidebarView, saveViewState, secondaryPresentation, selectSecondaryView, sidebarLayout, toggleViewState,
} from "@milo-platform/workbench/components/sidebar-views";

import { selectedActivity } from "@milo-platform/workbench/components/layout-visibility";

const owner = "fixture.plugin";
const activity = { id: owner + ".activity", owner, title: "Test" };
const primary = (name, movable = false) => ({
    id: owner + "." + name, owner, title: name, kind: "custom", region: "primary", activity: activity.id, movable,
});
const a = primary("one");
const b = primary("two", true);
const nav = { id: owner + ".nav", owner, title: "Navigation", kind: "navigation", activity: activity.id };
const inspector = { id: owner + ".inspector", owner, kind: "custom", region: "secondary" };
const entries = [nav, a, b, inspector];
const context = { layer: "workbench", flags: ["workbench"] };
const layout = (state, views = entries, activities = [activity]) => sidebarLayout(views, activities, state, context);
const ids = views => views.map(({ id }) => id);

test("user order is scoped to pane peers and leaves action navigation in registry order", () => {
    const state = defaultViewState();
    const panes = layout(state).primary.get(activity.id);
    assert.equal(reorderSidebarView(state, panes, a.id, -1), state);
    assert.equal(reorderSidebarView(state, panes, nav.id, 1), state);
    const reordered = reorderSidebarView(state, panes, a.id, 1);
    assert.deepEqual(ids(layout(reordered).primary.get(activity.id).filter(({ kind }) => kind === "custom")), [b.id, a.id]);
    assert.deepEqual(ids(layout(reordered).secondary), [inspector.id]);
    assert.deepEqual(state.order, []);
});

test("saved placement is applied only to a currently authorized view and supports returning to its activity", () => {
    const state = defaultViewState();
    assert.deepEqual([...layout(state).moves], [[b.id, "secondary"]]);
    let moved = moveSidebarView(state, b.id, "secondary");
    moved = moveSidebarView(moved, a.id, "secondary");
    assert.deepEqual(ids(layout(moved).primary.get(activity.id)), [nav.id, a.id]);
    assert.deepEqual(ids(layout(moved).secondary), [b.id, inspector.id]);
    assert.equal(layout(moved).moves.get(b.id), "primary");
    assert.deepEqual(ids(layout(moved, [inspector], []).secondary), [inspector.id]);
    assert.deepEqual(ids(layout(moved, [b, inspector], []).secondary), [inspector.id]);
    assert.deepEqual(ids(layout(moved, [{ ...b, owner: "fixture.foreign" }, inspector]).secondary), [inspector.id]);
    assert.deepEqual(ids(layout(moveSidebarView(moved, b.id, "primary")).primary.get(activity.id)), [nav.id, a.id, b.id]);
});

test("linked secondary activity follows its own view and leaves primary selection independent", () => {
    const linked = { id: owner + ".secondary", owner, secondaryView: inspector.id };
    assert.equal(activitySecondaryView(linked, layout(defaultViewState()).secondary), inspector);
    assert.equal(activitySecondaryView(linked, [{ ...inspector, owner: "fixture.foreign" }]), undefined);
    assert.equal(activitySecondaryView(linked, []), undefined);
    assert.equal(selectedActivity([linked, activity], linked), undefined);
    assert.equal(selectedActivity([linked, activity], activity), activity);
});

test("the linked secondary view keeps its standalone presentation when another view arrives", () => {
    const linked = { id: owner + ".secondary", owner, secondaryView: inspector.id };
    const activities = [linked, activity];
    const state = moveSidebarView(toggleViewState(defaultViewState(), inspector.id), b.id, "secondary");
    const initial = secondaryPresentation(activities, [inspector], state);
    const peers = layout(state).secondary;
    const loaded = secondaryPresentation(activities, peers, state);
    assert.equal(initial.standalone, inspector);
    assert.equal(loaded.standalone, inspector);
    assert.deepEqual(loaded.visible, [inspector]);

    const other = selectSecondaryView(state, b.id);
    assert.deepEqual(secondaryPresentation(activities, [inspector], other).visible, [inspector]);
    assert.deepEqual(secondaryPresentation(activities, peers, other).visible, [b]);
    const restored = selectSecondaryView(other, inspector.id);
    assert.deepEqual(secondaryPresentation(activities, peers, restored).visible, [inspector]);
    assert.deepEqual(restored.secondary, state.secondary);
});

test("visibility receives the effective location and blocks contextual move targets", () => {
    const view = { ...b, when: ({ location }) => location === "primary" };
    const state = defaultViewState();
    assert.deepEqual(ids(layout(state, [view]).primary.get(activity.id)), [b.id]);
    assert.equal(layout(state, [view]).moves.size, 0);
    assert.deepEqual(layout(moveSidebarView(state, b.id, "secondary"), [view]).secondary, []);
});

test("view layout migrates existing collapse preferences, validates entries, and resets cleanly", () => {
    const values = new Map([["milo.workbench.collapsedViews", JSON.stringify([a.id, "bad id", a.id, 42])]]);
    const storage = {
        getItem: (key) => values.get(key) ?? null,
        setItem: (key, value) => values.set(key, value),
        removeItem: (key) => values.delete(key),
    };
    const legacy = loadViewState(storage);
    assert.deepEqual([...legacy.collapsed], [a.id]);
    const state = selectSecondaryView(moveSidebarView(toggleViewState({ ...legacy, order: [b.id, a.id] }, b.id), b.id, "secondary"), b.id);
    saveViewState(storage, state);
    assert.equal(values.has("milo.workbench.collapsedViews"), false);
    assert.deepEqual(loadViewState(storage), state);

    const key = "milo.workbench.viewLayout";
    values.set(key, JSON.stringify({ version: 1, order: [null, "invalid id", a.id, a.id], collapsed: false, secondary: [inspector.id] }));
    const saved = loadViewState(storage);
    assert.deepEqual(saved.order, [a.id]);
    assert.equal(saved.collapsed.size, 0);
    assert.equal(layout(saved).moves.has(inspector.id), false);
    values.set(key, "{");
    assert.deepEqual(loadViewState(storage), defaultViewState());
    saveViewState(storage, defaultViewState());
    assert.equal(values.size, 0);
});

test("sidebar controls inherit action metadata and dispatch only in their contribution scope", async () => {
    const { ActionRegistry } = await import("@milo-platform/workbench/actions/registry");
    const { sidebarControls } = await import("@milo-platform/workbench/components/sidebar-actions");
    const registry = new ActionRegistry(() => context, () => {});
    const run = [];
    const ref = { id: owner + ".create" };
    registry.register({ ...ref, owner, title: "From action", run: () => run.push(ref.id) });
    const [create, foreign] = sidebarControls([
        { owner: "fixture.foreign", actions: [{ id: "foreign", action: ref, placement: "header", order: 20 }] },
        { owner, actions: [
            { id: "hidden", action: ref, placement: "header", when: () => false },
            { id: "create", action: ref, placement: "create", order: 10 },
        ] },
    ], registry, (value) => value);
    assert.equal(create.label, "From action");
    assert.equal(create.disabled, false);
    assert.equal(foreign.disabled, true);
    create.run();
    foreign.run();
    assert.deepEqual(run, [ref.id]);
});
