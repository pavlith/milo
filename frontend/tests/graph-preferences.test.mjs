import assert from "node:assert/strict";
import test from "node:test";
import { get } from "svelte/store";
import { configureGraphPreferences, createGraphPreferences, defaultGraphPreferences, graphPreferencesKey, normalizeGraphPreferences, updateGraphPreferences } from "../src/lib/modules/graph/preferences.ts";
import { createGraphSession } from "../src/lib/modules/graph/graph-session.ts";

function storage() {
    const values = new Map();
    return {
        getItem: key => values.get(key) ?? null,
        setItem: (key, value) => values.set(key, value),
        removeItem: key => values.delete(key),
    };
}

test("Graph preferences are validated, persisted and reset", () => {
    const prefs = storage();
    const first = createGraphPreferences(prefs);
    assert.deepEqual(get(first.state), defaultGraphPreferences());
    assert.equal(first.update({ depth: 4, direction: "incoming", hideIsolated: true, includeRelated: true }), true);
    const second = createGraphPreferences(prefs);
    assert.deepEqual(get(second.state), get(first.state));
    assert.equal(second.reset(), true);
    assert.equal(prefs.getItem(graphPreferencesKey), null);
    assert.deepEqual(get(second.state), defaultGraphPreferences());
    assert.deepEqual(normalizeGraphPreferences({ depth: 99, direction: "invalid", hideUnavailable: "true" }), defaultGraphPreferences());
    prefs.setItem(graphPreferencesKey, "{");
    assert.deepEqual(get(createGraphPreferences(prefs).state), defaultGraphPreferences());
});

test("Graph defaults apply to new sessions without altering existing tabs", () => {
    configureGraphPreferences(storage());
    const before = createGraphSession();
    assert.equal(updateGraphPreferences({ depth: 3, direction: "outgoing", hideUnavailable: true, highlightSelected: true }), true);
    const after = createGraphSession();
    assert.equal(before.depth, 2);
    assert.equal(after.depth, 3);
    assert.equal(after.direction, "outgoing");
    assert.equal(after.filters.hideUnavailable, true);
    assert.equal(after.filters.highlightSelected, true);
    assert.equal(before.filters.hideUnavailable, false);
});

test("Failed preference writes do not report changes as persisted", () => {
    const prefs = createGraphPreferences({ getItem: () => null, setItem: () => { throw Error("write"); }, removeItem: () => { throw Error("remove"); } });
    assert.equal(prefs.update({ depth: 4 }), false);
    assert.equal(prefs.reset(), false);
    assert.deepEqual(get(prefs.state), defaultGraphPreferences());
});
