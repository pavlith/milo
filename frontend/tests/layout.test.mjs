import assert from "node:assert/strict";
import { test } from "node:test";
import {
    activityClickOpens,
    activityStorageKey,
    hasActivityViews,
    loadContributionSelection,
    panelPresentation,
    panelStorageKey,
    paneVisible,
    resetPane,
    saveContributionSelection,
    selectedActivity,
    selectedPanel,
} from "@milo-platform/workbench/components/layout-visibility";
import { ContributionRegistry } from "@milo-platform/workbench/contributions";
import { actionIDs, paneAction, workbenchOwner } from "@milo-platform/workbench/actions/ids";
import { ActionRegistry } from "@milo-platform/workbench/actions/registry";
import { formatShortcut, resolveShortcut } from "@milo-platform/workbench/actions/shortcuts";
import { SearchRegistry } from "@milo-platform/workbench/search/registry";
import { paneDefaults } from "@milo-platform/workbench/state";
import { layoutRegions, registerLayoutActions } from "@milo-platform/workbench/actions/layout";

test("the activity preference survives deferred contributions and never selects a missing or foreign item", () => {
    const data = new Map();
    const storage = {
        getItem: (key) => data.get(key),
        setItem: (key, value) => data.set(key, value),
        removeItem: (key) => data.delete(key),
    };
    const activity = { id: "local.example.view", owner: "local.example" };
    saveContributionSelection(activityStorageKey, activity, storage);
    const saved = loadContributionSelection(activityStorageKey, storage);
    assert.deepEqual(saved, activity);
    assert.equal(selectedActivity([], saved), undefined);
    assert.equal(selectedActivity([{ ...activity, owner: "local" }], saved), undefined);
    assert.equal(selectedActivity([activity], saved), activity);

    const nav = { activity: activity.id, action: { id: "local.example.open" } };
    const hasView = hasActivityViews([nav], activity.id);
    assert.equal(activityClickOpens(false, false, hasView), true);
    assert.equal(activityClickOpens(true, true, hasView), false);
    assert.equal(activityClickOpens(true, false, hasView), true);
    assert.equal(activityClickOpens(false, false, hasActivityViews([], activity.id)), false);

    saveContributionSelection(activityStorageKey, undefined, storage);
    assert.equal(loadContributionSelection(activityStorageKey, storage), undefined);
    data.set(activityStorageKey, JSON.stringify({ ...activity, owner: "foreign" }));
    assert.equal(loadContributionSelection(activityStorageKey, storage), undefined);
    data.set(activityStorageKey, "{");
    assert.equal(loadContributionSelection(activityStorageKey, storage), undefined);
});

test("Focus Mode masks PaneForge visibility without changing live or remembered sizes", () => {
    const makePane = (size, remembered) => ({
        size,
        remembered,
        isExpanded() {
            return this.size > 0;
        },
        resize(next) {
            this.size = next;
        },
        collapse() {
            if (this.size > 0) this.remembered = this.size;
            this.size = 0;
        },
    });
    const panes = {
        primary: makePane(31, 24),
        panel: makePane(39, 26),
        secondary: makePane(0, 27),
    };
    const geometry = () => layoutRegions.map((region) => [panes[region].size, panes[region].remembered]);
    const visible = (focus) => layoutRegions.map((region) => paneVisible(panes[region], focus));
    const before = geometry();
    assert.deepEqual(visible(false), [true, true, false]);
    assert.deepEqual(visible(true), [false, false, false]);
    assert.deepEqual(visible(false), [true, true, false]);
    assert.deepEqual(geometry(), before);
    assert.equal(paneVisible(panes.primary, false, false), false);

    for (const region of layoutRegions) resetPane(panes[region], region);
    assert.deepEqual(geometry(), [
        [paneDefaults.primary.size, 24],
        [0, paneDefaults.panel.size],
        [0, paneDefaults.secondary.size],
    ]);
});

test("layout actions use distinct shortcuts and preserve owner and modal isolation", async () => {
    let layer = "workbench";
    let secondaryAvailable = true;
    const context = () => ({ layer, flags: [layer] });
    const actions = new ActionRegistry(context, () => {});
    const contributions = new ContributionRegistry(actions, new SearchRegistry());
    const calls = [];
    contributions.activate(workbenchOwner, (add) =>
        registerLayoutActions(add, () => ({
            isOpen: (region) => region === "panel",
            canToggle: (region) => region !== "secondary" || secondaryAvailable,
            toggle: (region) => calls.push(region),
            reset: () => calls.push("reset"),
            toggleFocusMode: () => calls.push("focus"),
            isPanelMaximized: () => false,
            togglePanelMaximized: () => calls.push("maximize"),
        }))
    );
    const shortcut = (key, altKey = false) =>
        resolveShortcut(
            actions,
            { key, code: "Key" + key.toUpperCase(), ctrlKey: true, shiftKey: false, altKey },
            context(),
            false,
            true
        );
    assert.equal(shortcut("b"), paneAction("primary"));
    assert.equal(shortcut("j"), paneAction("panel"));
    assert.equal(shortcut("b", true), paneAction("secondary"));
    assert.equal(formatShortcut(actions.lookup(paneAction("secondary")).binding, false), "Ctrl+Alt+B");
    assert.equal(shortcut("j", true), undefined);
    await actions.invoke({ id: shortcut("b") });
    await actions.invoke({ id: shortcut("j") });
    await actions.invoke({ id: shortcut("b", true) });
    secondaryAvailable = false;
    assert.equal(shortcut("b", true), undefined);
    assert.equal(await actions.invoke({ id: actionIDs.resetLayout }, "local.example"), false);
    layer = "modal";
    assert.equal(shortcut("b"), undefined);
    assert.equal(await actions.invoke({ id: actionIDs.focusMode }), false);
    layer = "command";
    await actions.invoke({ id: actionIDs.resetLayout });
    await actions.invoke({ id: actionIDs.focusMode });
    await actions.invoke({ id: actionIDs.maximizePanel });
    assert.deepEqual(calls, ["primary", "panel", "secondary", "reset", "focus", "maximize"]);
});

test("panel preference restores only the saved owner and falls back without replacing the preference", () => {
    const data = new Map();
    const storage = {
        getItem: (key) => data.get(key),
        setItem: (key, value) => data.set(key, value),
        removeItem: (key) => data.delete(key),
    };
    const output = { id: "milo.logger.output", owner: "milo.logger" };
    const extension = { id: "example.ext.panel", owner: "example.ext" };
    const foreign = { ...extension, owner: "example" };
    saveContributionSelection(panelStorageKey, extension, storage);
    const saved = loadContributionSelection(panelStorageKey, storage);
    assert.deepEqual(saved, extension);
    assert.equal(selectedPanel([output, foreign], saved), output);
    assert.equal(selectedPanel([], saved), undefined);
    assert.equal(selectedPanel([output, extension], saved), extension);
    saveContributionSelection(panelStorageKey, undefined, storage);
    assert.equal(selectedPanel([output, extension], loadContributionSelection(panelStorageKey, storage)), output);
});

test("Bottom Panel maximization and Focus Mode preserve PaneForge height and respect collapse", () => {
    const pane = {
        height: 34,
        isExpanded() {
            return this.height > 0;
        },
    };
    assert.equal(panelPresentation(pane, false, false), "normal");
    assert.equal(panelPresentation(pane, false, true), "maximized");
    assert.equal(panelPresentation(pane, true, true), "hidden");
    assert.equal(panelPresentation(pane, false, true), "maximized");
    assert.equal(panelPresentation(pane, false, false), "normal");
    assert.equal(pane.height, 34);
    pane.height = 0;
    assert.equal(panelPresentation(pane, false, true), "hidden");
});
