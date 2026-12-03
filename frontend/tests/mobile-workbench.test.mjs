import assert from "node:assert/strict";
import { test } from "node:test";
import { get } from "svelte/store";
import { actionIDs, workbenchOwner } from "../src/lib/modules/action/ids.ts";
import { createAndroidAdapter } from "../src/lib/platform/mobile/adapter.ts";
import { eventAction, registerMobileDiagnostics } from "../src/lib/workbench/mobile/diagnostics.ts";
import { createMobileNavigation } from "../src/lib/workbench/mobile/navigation.ts";
import { createMobilePreferences, mobileThemeKey } from "../src/lib/workbench/mobile/preferences.ts";
import { createMobileSearch } from "../src/lib/workbench/mobile/search.ts";
import { createEditorNavigation } from "../src/lib/workbench/shared/navigation.ts";
import { createWorkbenchRuntime } from "../src/lib/workbench/shared/runtime.ts";

const owner = "test.mobile";
const home = owner + ".home";
const search = owner + ".search";
const settings = owner + ".settings";
const about = owner + ".about";
const editor = owner + ".resource";
const component = () => {};
const settle = () => new Promise((resolve) => setImmediate(resolve));

function runtime(options) {
    return createWorkbenchRuntime({
        context: () => ({ layer: "workbench", flags: ["workbench"] }),
        report() {},
        ...options,
    });
}

function setup(t, { editorFeedback, dismiss = () => false, nativeBack = null, createSession } = {}) {
    const workbench = runtime({ editorFeedback });
    const { contributions, manager, lifetime, actions } = workbench;
    t.after(() => lifetime.dispose());
    contributions.activate(owner, (add) => {
        for (const id of [home, search, settings]) {
            add("mobileDestination", { id, title: id, placement: "primary" }, { component });
        }
        add(
            "editor",
            {
                id: editor,
                title: "Resource",
                kind: "resource",
                choices: ["a", "b"].map((resource) => ({ id: owner + "." + resource, title: resource, resource })),
            },
            { describe: (resource) => ({ title: resource }), load: async () => ({ default: component }), createSession }
        );
    });
    const navigation = createMobileNavigation(
        manager,
        contributions.mobileDestinations,
        home,
        lifetime,
        nativeBack,
        dismiss
    );
    const shared = createEditorNavigation(manager, undefined, navigation.showActiveResource);
    contributions.activate(workbenchOwner, shared.register);
    return {
        ...workbench,
        navigation,
        current: () => get(navigation).current,
        open: (resource) =>
            actions.invoke({ id: actionIDs.openEditor, args: { choice: owner + "." + resource } }, workbenchOwner),
    };
}

test("mobile destinations follow registration and Back works with unavailable native capability", async (t) => {
    let modal = true;
    const { contributions, navigation, current } = setup(t, {
        dismiss: () => {
            if (!modal) return false;
            modal = false;
            return true;
        },
    });
    assert.deepEqual(current(), { kind: "screen", id: home });
    navigation.selectPrimary(owner + ".missing");
    assert.equal(current().id, home);

    const dispose = contributions.register(
        owner,
        "mobileDestination",
        { id: about, title: "About", placement: "screen" },
        { component }
    );
    navigation.selectPrimary(settings);
    navigation.openScreen(about);
    assert.equal(current().id, about);
    assert.equal(await navigation.back(), true);
    assert.equal(current().id, about, "Back dismisses the modal first");
    assert.equal(await dispose(), true);
    assert.equal(current().id, settings);
    assert.equal(await navigation.back(), true);
    assert.equal(current().id, home);
    assert.equal(await navigation.back(), false);
});

test("shared editor opens and focuses the same resource and Back returns in mobile stack order", async (t) => {
    const { actions, manager, navigation, current, open } = setup(t);
    navigation.selectPrimary(search);
    assert.equal(await open("a"), true);
    const first = current();
    assert.equal(first.kind, "resource");
    assert.equal(await open("b"), true);
    const second = current();
    assert.notEqual(first.id, second.id);
    assert.equal(await actions.invoke({ id: actionIDs.focusTab, args: { tab: first.id } }, workbenchOwner), true);
    assert.deepEqual(current(), first);
    assert.equal(await open("a"), true);
    assert.equal(manager.focusedGroup.tabs.length, 2);
    assert.equal(await navigation.back(), true);
    assert.deepEqual(current(), second);
    assert.equal(manager.focusedGroup.activeId, second.id);
    assert.equal(await navigation.back(), true);
    assert.deepEqual(current(), { kind: "screen", id: search });
    assert.equal(manager.focusedGroup.tabs.length, 0);
});

test("cancelled or failed dirty closes keep the editor and its session on screen", async (t) => {
    let dirty;
    let decide;
    let discarded = false;
    let disposals = 0;
    let failure;
    const { manager, navigation, current, open } = setup(t, {
        dismiss: () => {
            if (!decide) return false;
            decide("cancel");
            decide = undefined;
            return true;
        },
        editorFeedback: {
            confirm: () => new Promise((resolve) => (decide = resolve)),
            failed: (_tab, operation) => (failure = operation),
        },
        createSession: (_input, onChange) => {
            dirty = onChange;
            return { save: () => false, discard: () => (discarded = true), dispose: () => disposals++ };
        },
    });

    navigation.selectPrimary(settings);
    await open("a");
    const resource = current();
    const context = manager.context(resource.id);
    dirty(true);
    const cancelled = navigation.back();
    assert.equal(await navigation.back(), true, "Back cancels the existing confirmation");
    assert.equal(await cancelled, false);
    assert.deepEqual(current(), resource);
    assert.equal(manager.context(resource.id), context);

    const failed = navigation.back();
    decide("save");
    assert.equal(await failed, false);
    assert.equal(failure, "save");
    assert.deepEqual(current(), resource);
    assert.equal(disposals, 0);
    decide = undefined;

    const closed = navigation.back();
    decide("discard");
    assert.equal(await closed, true);
    assert.equal(discarded, true);
    assert.equal(disposals, 1);
    assert.equal(current().id, settings);
});

test("mobile search cancels stale queries and cancels providers on screen exit", async (t) => {
    const workbench = runtime();
    t.after(() => workbench.lifetime.dispose());
    const mobile = createMobileSearch(workbench);
    const requests = [];
    let called = 0;
    workbench.contributions.activate(owner, (add) => {
        add("action", { id: owner + ".run", title: "Run" }, { run: () => called++ });
        add(
            "searchProvider",
            { id: owner + ".provider", label: "Provider", limit: 3, timeoutMS: 1000 },
            {
                query: (query, _limit, signal) => new Promise((resolve) => requests.push({ query, signal, resolve })),
            }
        );
    });
    const providers = get(workbench.searches);
    mobile.run("first", providers);
    const leave = mobile.run("second", providers);
    assert.equal(requests[0].signal.aborted, true);
    requests[0].resolve([{ id: "stale", title: "Stale" }]);
    requests[1].resolve([{ id: "live", title: "Live", action: { id: owner + ".run" } }]);
    await settle();
    const [result] = get(mobile.groups)[0].results;
    assert.equal(result.title, "Live");
    assert.equal(await mobile.invoke({ ...result, owner: "test.other" }), false);
    assert.equal(await mobile.invoke(result), true);
    assert.equal(called, 1);
    leave();

    mobile.query.set("keep me");
    const exit = mobile.run(get(mobile.query), providers);
    exit();
    assert.equal(requests[2].signal.aborted, true);
    assert.deepEqual(get(mobile.groups), []);
    assert.equal(get(mobile.query), "keep me");
});

function platformFixture(host = {}) {
    const profile = new Map();
    const themeChanges = new EventTarget();
    themeChanges.matches = true;
    const colors = [];
    const storage = {
        getItem: (key) => profile.get(key) ?? null,
        setItem: (key, value) => profile.set(key, value),
        removeItem: (key) => profile.delete(key),
    };
    const platform = createAndroidAdapter(
        { storage: () => storage, systemTheme: themeChanges, applyTheme: (color) => colors.push(color) },
        { ...host, nonce: () => "nonce" }
    );
    return { platform, profile, storage, colors, themeChanges };
}

test("mobile theme validates persisted values and applies changes when profile access fails", (t) => {
    const { platform, profile, storage, colors, themeChanges } = platformFixture();
    t.after(platform.dispose);
    profile.set(mobileThemeKey, "invalid");
    const preferences = createMobilePreferences(platform);
    assert.deepEqual(get(preferences), { mode: "system", available: true });
    assert.equal(colors.at(-1), "dark");

    preferences.setTheme("light");
    assert.equal(colors.at(-1), "light");
    assert.equal(profile.get(mobileThemeKey), "light");
    assert.equal(get(createMobilePreferences(platform)).mode, "light");

    storage.setItem = () => {
        throw new Error("write denied");
    };
    preferences.setTheme("dark");
    assert.deepEqual(get(preferences), { mode: "dark", available: false });
    assert.equal(colors.at(-1), "dark");
    assert.equal(profile.get(mobileThemeKey), "light");
    storage.getItem = () => {
        throw new Error("read denied");
    };
    const fallback = createMobilePreferences(platform);
    assert.deepEqual(get(fallback), { mode: "system", available: false });
    themeChanges.matches = false;
    themeChanges.dispatchEvent(new Event("change"));
    assert.equal(colors.at(-1), "light");
});

test("mobile runtime disposal stops native listeners, provider requests and resource sessions", async (t) => {
    let eventSignal;
    let eventDisposals = 0;
    const { platform, colors, themeChanges } = platformFixture({
        emitProbe: async (_nonce, signal) => {
            eventSignal = signal;
        },
        onProbe: () => () => eventDisposals++,
    });
    assert.equal(platform.navigation.nativeBack, null);
    let nativeBack;
    let backDisposals = 0;
    let editorDisposals = 0;
    const workbench = setup(t, {
        nativeBack: {
            subscribe(receive) {
                nativeBack = receive;
                return () => backDisposals++;
            },
        },
        createSession: () => ({ dispose: () => editorDisposals++ }),
    });
    const { lifetime, manager, navigation, current, open, contributions } = workbench;
    lifetime.add(platform.dispose);
    const diagnostics = registerMobileDiagnostics(workbench, platform.diagnostics);
    const event = diagnostics.invoke(eventAction);
    let searchSignal;
    contributions.register(
        owner,
        "searchProvider",
        { id: owner + ".slow", label: "Slow", limit: 1, timeoutMS: 1000 },
        {
            query: (_query, _limit, signal) =>
                new Promise((resolve) => {
                    searchSignal = signal;
                    signal.addEventListener("abort", () => resolve([]), { once: true });
                }),
        }
    );
    const mobile = createMobileSearch(workbench);
    mobile.run("a", get(workbench.searches));

    navigation.selectPrimary(search);
    assert.equal(current().id, search);
    nativeBack();
    assert.equal(current().id, home);
    await open("a");
    manager.context(current().id);

    await lifetime.dispose();
    assert.equal(await event, false);
    assert.equal(eventSignal.aborted, true);
    assert.equal(searchSignal.aborted, true);
    assert.equal(eventDisposals, 1);
    assert.equal(backDisposals, 1);
    assert.equal(editorDisposals, 1);
    const changes = colors.length;
    themeChanges.dispatchEvent(new Event("change"));
    assert.equal(colors.length, changes);
    assert.equal(await navigation.back(), false);
    assert.deepEqual(get(contributions.mobileDestinations), []);
});
