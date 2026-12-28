import assert from "node:assert/strict";
import { test } from "node:test";
import {
    activityClickOpens,
    activityStorageKey,
    loadContributionSelection,
    panelStorageKey,
    saveContributionSelection,
    selectedActivity,
    selectedPanel,
} from "@pavlith/ide/desktop/components/layout-visibility";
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

    assert.equal(activityClickOpens(false, false), true);
    assert.equal(activityClickOpens(true, true), false);
    assert.equal(activityClickOpens(true, false), true);

    saveContributionSelection(activityStorageKey, undefined, storage);
    assert.equal(loadContributionSelection(activityStorageKey, storage), undefined);
    data.set(activityStorageKey, JSON.stringify({ ...activity, owner: "foreign" }));
    assert.equal(loadContributionSelection(activityStorageKey, storage), undefined);
    data.set(activityStorageKey, "{");
    assert.equal(loadContributionSelection(activityStorageKey, storage), undefined);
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
    const plugin = { id: "example.ext.panel", owner: "example.ext" };
    const foreign = { ...plugin, owner: "example" };
    saveContributionSelection(panelStorageKey, plugin, storage);
    const saved = loadContributionSelection(panelStorageKey, storage);
    assert.deepEqual(saved, plugin);
    assert.equal(selectedPanel([output, foreign], saved), output);
    assert.equal(selectedPanel([], saved), undefined);
    assert.equal(selectedPanel([output, plugin], saved), plugin);
    saveContributionSelection(panelStorageKey, undefined, storage);
    assert.equal(selectedPanel([output, plugin], loadContributionSelection(panelStorageKey, storage)), output);
});
