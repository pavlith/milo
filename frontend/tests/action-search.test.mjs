import assert from "node:assert/strict";
import { test } from "node:test";
import { dialogFocus } from "@milo-platform/ui/dialog-focus";
import { ContributionRegistry } from "@milo-platform/workbench/contributions";
import { EditorManager } from "@milo-platform/workbench/editors/manager";
import { actionLayer } from "@milo-platform/workbench/actions/context";
import { actionIDs } from "@milo-platform/workbench/actions/ids";
import { ActionRegistry } from "@milo-platform/workbench/actions/registry";
import { bindShortcuts, formatShortcut, resolveShortcut } from "@milo-platform/workbench/actions/shortcuts";
import { commandHistoryKey, commandHistoryLimit, loadCommandHistory, rememberCommand } from "@milo-platform/workbench/actions/history";
import { fuzzyScore, highlightMatch, rankMatches, searchTerms } from "@milo-platform/workbench/search/fuzzy";
import { nextRegion } from "@pavlith/ide/desktop/components/workbench-focus";
import { connectCatalog } from "../src/lib/modules/backend-catalog.ts";
import { SearchRegistry } from "@milo-platform/workbench/search/registry";
import { registerEditorActions } from "../src/lib/workbench-editor-actions.ts";

const workbench = { layer: "workbench", flags: ["workbench"] };
const editorContext = { layer: "workbench", flags: ["workbench", "group", "editor"] };
const entry = (id, opts = {}) => ({ id: "test." + id, owner: "test", title: id, run() {}, ...opts });
const pause = () => new Promise((resolve) => setTimeout(resolve, 0));

test("dispatch validates notification ownership, availability, context and arguments", async () => {
    let context = workbench;
    let enabled = true;
    let runs = 0;
    const failures = [];
    const actions = new ActionRegistry(
        () => context,
        (failure) => failures.push(failure)
    );
    const action = entry("open", {
        requires: ["editor"],
        delegates: ["test.sender"],
        enabled: () => enabled,
        validate: (args) => Object.keys(args).length === 1 && args.tab === "existing",
        run: () => runs++,
    });
    const dispose = actions.register(action);
    assert.throws(() => actions.register(action), /Duplicate action ID/);
    const ref = { id: action.id, args: { tab: "existing" } };
    assert.equal(await actions.invoke(ref, "test.sender"), false);
    context = editorContext;
    assert.equal(await actions.invoke(ref, "test.other"), false);
    assert.equal(await actions.invoke({ ...ref, args: { tab: 2 } }, "test.sender"), false);
    assert.equal(await actions.invoke(ref, "test.sender"), true);
    enabled = false;
    assert.equal(await actions.invoke(ref, "test.sender"), false);
    actions.removeOwner("test");
    assert.equal(await actions.invoke(ref, "test.sender"), false);
    actions.register(action);
    dispose();
    assert.ok(actions.lookup(action.id));
    assert.equal(runs, 1);
    assert.deepEqual(failures, ["unavailable", "unavailable", "arguments", "unavailable", "missing"]);
});

test("asynchronous failure is reported safely, and cancellation reaches started handlers", async () => {
    const failures = [];
    const actions = new ActionRegistry(
        () => workbench,
        (failure) => failures.push(failure)
    );
    actions.register(
        entry("failure", {
            run: async () => {
                throw Error("internal detail");
            },
        })
    );
    assert.equal(await actions.invoke({ id: "test.failure" }), false);
    assert.deepEqual(failures, ["failed"]);

    let signals = 0;
    const def = entry("cancel", {
        run: (_args, signal) =>
            new Promise((_resolve, reject) =>
                signal.addEventListener(
                    "abort",
                    () => {
                        signals++;
                        reject(signal.reason);
                    },
                    { once: true }
                )
            ),
    });
    actions.register(def);
    const controller = new AbortController();
    const invocation = actions.invoke({ id: def.id }, "", { signal: controller.signal });
    controller.abort();
    assert.equal(await invocation, false);
    const another = actions.invoke({ id: def.id });
    actions.removeOwner(def.owner);
    assert.equal(await another, false);
    assert.equal(signals, 2);
    assert.deepEqual(failures, ["failed"]);
});

const key = (opts = {}) => ({
    key: "p",
    ctrlKey: true,
    shiftKey: false,
    defaultPrevented: false,
    composedPath: () => [],
    preventDefault() {
        this.defaultPrevented = true;
    },
    ...opts,
});

test("shortcuts scope layered contexts, reject ties and preserve native controls", async () => {
    let layer = workbench;
    let runs = 0;
    const actions = new ActionRegistry(() => layer, assert.fail);
    actions.register(entry("global", { binding: { key: "p" }, run: () => runs++ }));
    const removeDuplicate = actions.register(entry("duplicate", { binding: { key: "P" } }));
    const resolve = (event = key(), editable = false) => resolveShortcut(actions, event, layer, false, editable);
    assert.equal(resolve(), undefined);
    removeDuplicate();
    assert.equal(resolve(), "test.global");
    assert.equal(resolve(key(), true), undefined);
    const removeLocal = actions.register(entry("editor", { binding: { key: "p", context: "editor", editable: true } }));
    layer = editorContext;
    assert.equal(resolve(), "test.editor");
    assert.equal(resolve(key(), true), "test.editor");
    actions.register(entry("group", { binding: { key: "p", context: "group" }, enabled: () => false }));
    assert.equal(resolve(), "test.editor");
    const removeGroup = actions.register(entry("enabled-group", { binding: { key: "p", context: "group" } }));
    assert.equal(resolve(), undefined);
    removeGroup();
    removeLocal();
    for (const ignore of [
        { repeat: true },
        { isComposing: true },
        { keyCode: 229 },
        { defaultPrevented: true },
        { altKey: true },
    ]) {
        assert.equal(resolve(key(ignore)), undefined);
    }
    layer = { layer: "search", flags: ["search", "editor"] };
    assert.equal(resolve(), undefined);
    layer = { layer: "modal", flags: ["modal", "editor"] };
    assert.equal(resolve(), undefined);
    actions.register(entry("modal", { binding: { key: "p", context: "modal" } }));
    assert.equal(resolve(), "test.modal");
    layer = workbench;
    actions.register(entry("physical", { binding: { key: "\\", code: "Backslash" } }));
    assert.equal(resolve(key({ key: "ß", code: "Backslash" })), "test.physical");
    actions.register(entry("previous", { binding: { key: "tab", code: "Tab", shift: true } }));
    assert.equal(resolve(key({ key: "ISO_Left_Tab", code: "Tab", shiftKey: true })), "test.previous");

    const listeners = new Set();
    const target = {
        addEventListener: (name, cb) => {
            assert.equal(name, "keydown");
            listeners.add(cb);
        },
        removeEventListener: (_name, cb) => listeners.delete(cb),
    };
    const unbind = bindShortcuts(actions, target, false, () => false);
    assert.equal(listeners.size, 1);
    const event = key();
    for (const listener of listeners) listener(event);
    await pause();
    assert.equal(event.defaultPrevented, true);
    assert.equal(runs, 1);
    unbind();
    assert.equal(listeners.size, 0);
});

const provider = (id, query, opts = {}) => ({
    id: "test." + id,
    owner: "test",
    label: id,
    limit: 1,
    timeoutMS: 2000,
    query,
    ...opts,
});
const result = (id) => ({ id, title: id });

test("search publishes progressive bounded groups in stable order and isolates failures and timeouts", async () => {
    const searches = new SearchRegistry();
    let slow;
    let observedTimeout = false;
    searches.register(
        provider(
            "slow",
            () =>
                new Promise((resolve) => {
                    slow = resolve;
                })
        )
    );
    searches.register(
        provider("fail", async () => {
            throw new Error("private");
        })
    );
    searches.register(provider("fast", () => [result("one"), result("two")]));
    const publications = [];
    let settled;
    const complete = new Promise((resolve) => {
        settled = resolve;
    });
    searches.register(
        provider(
            "timeout",
            (_q, _limit, signal) =>
                new Promise(() => {
                    signal.addEventListener(
                        "abort",
                        () => {
                            observedTimeout = true;
                        },
                        { once: true }
                    );
                }),
            { timeoutMS: 20 }
        )
    );
    const session = searches.session((groups) => {
        publications.push(groups);
        if (groups.every((group) => !group.pending)) settled();
    });
    const providers = ["slow", "fail", "fast", "timeout"].map((id) => searches.lookup("test." + id));
    assert.throws(() => searches.register(providers[0]), /Duplicate search provider ID/);
    session.query("q", providers);
    await pause();
    const partial = publications.at(-1);
    assert.deepEqual(
        partial.map(({ provider }) => provider.id),
        ["test.fail", "test.fast", "test.slow", "test.timeout"]
    );
    assert.equal(partial[0].error, "failed");
    assert.deepEqual(
        partial[1].results.map(({ id }) => id),
        ["one"]
    );
    assert.equal(partial[2].pending, true);
    slow([result("late")]);
    await complete;
    assert.equal(publications.at(-1)[3].error, "timeout");
    assert.equal(observedTimeout, true);
    session.cancel();
});

test("superseding a query rejects late responses and owner cleanup stops running providers", async () => {
    const searches = new SearchRegistry();
    const pending = new Map();
    const batches = [];
    const def = provider(
        "stale",
        (query, _limit, signal) =>
            new Promise((resolve) => {
                pending.set(query, { signal, resolve });
            })
    );
    searches.register(def);
    const registered = searches.lookup(def.id);
    const session = searches.session((groups) => batches.push(groups));
    session.query("old", [registered]);
    session.query("new", [registered]);
    assert.equal(pending.get("old").signal.aborted, true);
    pending.get("new").resolve([result("new")]);
    await pause();
    const latest = batches.at(-1);
    pending.get("old").resolve([result("old")]);
    await pause();
    assert.equal(batches.at(-1), latest);
    assert.equal(latest[0].results[0].id, "new");
    session.query("remove", [registered]);
    searches.removeOwner("test");
    assert.equal(pending.get("remove").signal.aborted, true);
    assert.equal(searches.lookup(def.id), undefined);
    await pause();
    assert.equal(batches.at(-1)[0].pending, false);
});

test("registered editor commands use the dirty-close lifecycle, reopen history and close an empty split", async (t) => {
    let context = editorContext;
    const actions = new ActionRegistry(() => context, assert.fail);
    const contributions = new ContributionRegistry(actions, new SearchRegistry());
    const registry = contributions.editors;
    const choice = { id: "test.sample", title: "Sample" };
    let decision = "cancel";
    let markDirty;
    registry.register({
        id: choice.id,
        ownerId: "test",
        title: "Sample",
        kind: "singleton",
        load: async () => null,
        createSession: (_tab, change) => {
            markDirty = change;
            return { discard: () => true };
        },
    });
    const original = globalThis.document;
    globalThis.document = { getElementById: () => undefined };
    t.after(() => {
        globalThis.document = original;
    });
    const manager = new EditorManager(registry, undefined, { confirm: () => Promise.resolve(decision) });
    const dispose = contributions.activate("milo.workbench", (add) =>
        registerEditorActions(add, manager, () => manager.state)
    );
    assert.equal(actions.lookup(actionIDs.previousTab).binding.code, "Tab");
    await actions.invoke({ id: actionIDs.openEditor, args: { choice: choice.id } });
    const id = manager.focusedGroup.activeId;
    manager.context(id);
    markDirty(true);
    await actions.invoke({ id: actionIDs.closeTab });
    assert.equal(manager.focusedGroup.activeId, id);
    assert.equal(manager.focusedGroup.tabs[0].dirty, true);
    decision = "discard";
    await actions.invoke({ id: actionIDs.closeTab });
    assert.equal(manager.focusedGroup.activeId, null);
    await actions.invoke({ id: actionIDs.reopenTab });
    assert.equal(manager.focusedGroup.tabs[0].title, "Sample");
    const restored = manager.focusedGroup.activeId;
    manager.split("horizontal");
    context = { layer: "workbench", flags: ["workbench", "group", "multiple-groups"] };
    assert.equal(manager.focusedGroup.activeId, null);
    assert.equal(actions.status({ id: actionIDs.closeTab }), "enabled");
    assert.equal(await actions.invoke({ id: actionIDs.closeTab }), true);
    assert.equal(manager.state.groups.length, 1);
    assert.equal(manager.focusedGroup.activeId, restored);
    await dispose();
    assert.equal(actions.lookup(actionIDs.closeTab), undefined);
});

test("native catalog invalidation discards a stale snapshot and disposes projections and inflight loads", async () => {
    let invalidate;
    let released = false;
    const reads = [];
    const projected = new Set();
    const disconnect = connectCatalog(
        (signal) => new Promise((resolve) => reads.push({ signal, resolve })),
        (callback) => {
            invalidate = callback;
            return () => {
                released = true;
            };
        },
        ({ id }) => {
            projected.add(id);
            return () => projected.delete(id);
        },
        assert.fail
    );
    invalidate();
    invalidate();
    reads[0].resolve([{ id: "old" }]);
    await pause();
    assert.equal(reads.length, 2);
    assert.equal(projected.size, 0);
    reads[1].resolve([{ id: "new" }]);
    await pause();
    assert.deepEqual([...projected], ["new"]);
    invalidate();
    reads[2].resolve([]);
    await pause();
    assert.equal(projected.size, 0);
    invalidate();
    disconnect();
    assert.equal(reads[3].signal.aborted, true);
    assert.equal(released, true);
    reads[3].resolve([{ id: "late" }]);
    await pause();
    assert.equal(projected.size, 0);
});

test("modal action availability follows the open state as focus moves or outlives a dialog", async () => {
    let modal = true;
    let palette = false;
    const context = () => {
        const layer = actionLayer(modal, palette, ">Settings");
        return { layer, flags: [layer] };
    };
    const actions = new ActionRegistry(context, () => {});
    const ref = { id: actionIDs.settings };
    let invoked = 0;
    actions.register({
        ...ref,
        owner: "milo.settings",
        title: "Settings",
        binding: { key: ",", code: "Comma", editable: true },
        available: ({ layer }) => layer !== "modal",
        run: () => invoked++,
    });
    const shortcut = () => resolveShortcut(actions, key({ key: ",", code: "Comma" }), context(), false, true);

    assert.equal(actions.status(ref), "unavailable");
    assert.equal(await actions.invoke(ref), false);
    assert.equal(shortcut(), undefined);
    palette = true;
    assert.equal(context().layer, "modal");
    modal = false;
    assert.equal(context().layer, "command");
    assert.equal(actions.status(ref), "enabled");
    assert.equal(shortcut(), undefined);
    palette = false;
    assert.equal(shortcut(), ref.id);
    assert.equal(await actions.invoke(ref), true);
    assert.equal(invoked, 1);
});

test("dialog focus returns to the menu trigger after its portaled item is removed", async (t) => {
    const savedDocument = globalThis.document;
    const savedElement = globalThis.HTMLElement;
    t.after(() => {
        if (savedDocument === undefined) delete globalThis.document;
        else globalThis.document = savedDocument;
        if (savedElement === undefined) delete globalThis.HTMLElement;
        else globalThis.HTMLElement = savedElement;
    });

    class Element {
        isConnected = true;
        disabled = false;
        menu;
        modal = false;
        inert = false;
        closest(selector) {
            if (selector === '[data-slot="menubar-content"]') return this.menu;
            if (selector.includes('dialog:modal')) return this.modal ? this : null;
            if (selector === '[inert]') return this.inert ? this : null;
            return null;
        }
        matches() {
            return this.disabled;
        }
        contains(element) { return element === this; }
        focus() {
            document.activeElement = this;
        }
    }

    globalThis.HTMLElement = Element;
    const body = new Element();
    const item = new Element();
    const trigger = new Element();
    const fallback = new Element();
    item.menu = { getAttribute: () => "edit-menu" };
    globalThis.document = {
        body,
        activeElement: item,
        getElementById: (id) => (id === "edit-menu" ? trigger : null),
        querySelector: (selector) => selector.includes("dialog:modal") ? null : fallback,
    };

    const focus = dialogFocus("[data-command-center]");
    focus.capture();
    item.isConnected = false;
    document.activeElement = body;
    const event = new Event("close", { cancelable: true });
    focus.restore(event);
    assert.equal(event.defaultPrevented, true);
    await pause();
    assert.equal(document.activeElement, trigger);

    focus.capture();
    trigger.disabled = true;
    document.activeElement = body;
    focus.restore(new Event("close"));
    await pause();
    assert.equal(document.activeElement, fallback);

    focus.capture();
    const nextDialog = new Element();
    nextDialog.modal = true;
    document.activeElement = nextDialog;
    focus.restore(new Event("close"));
    await pause();
    assert.equal(document.activeElement, nextDialog);

    // A disconnected or inert origin must not receive focus.
    trigger.disabled = false;
    trigger.inert = true;
    focus.capture(trigger);
    document.activeElement = body;
    focus.restore();
    await pause();
    assert.equal(document.activeElement, fallback);

    // A stale close must not override a newly captured origin.
    trigger.inert = false;
    focus.capture(trigger);
    document.activeElement = body;
    focus.restore();
    focus.capture(fallback);
    await pause();
    assert.equal(document.activeElement, body);
    focus.restore();
    await pause();
    assert.equal(document.activeElement, fallback);

    // A detached fallback must not receive focus either.
    trigger.isConnected = false;
    fallback.isConnected = false;
    focus.capture(trigger);
    document.activeElement = body;
    focus.restore();
    await pause();
    assert.equal(document.activeElement, body);
});


test("fuzzy ranking prioritizes exact titles, supports accents and highlights original characters", () => {
    const terms = searchTerms("SET");
    const items = [{ id: "c", title: "Reset layout" }, { id: "a", title: "Settings" }, { id: "b", title: "Set" }];
    assert.deepEqual(rankMatches(items, terms, (item) => [item.title]).map(({ id }) => id), ["b", "a", "c"]);
    assert.notEqual(fuzzyScore(searchTerms("stng"), ["Settings"]), undefined);
    assert.equal(fuzzyScore(searchTerms("xyz"), ["Settings"]), undefined);
    assert.deepEqual(highlightMatch("Éditeur", searchTerms("edi")), [
        { text: "Édi", match: true }, { text: "teur", match: false },
    ]);
    assert.deepEqual(highlightMatch("e\u0301", searchTerms("e")), [{ text: "e\u0301", match: true }]);
});

test("command history is bounded, owner-scoped, deduplicated and survives invalid storage", () => {
    const data = new Map();
    const storage = { getItem: (key) => data.get(key), setItem: (key, value) => data.set(key, value) };
    data.set(commandHistoryKey, "{");
    assert.deepEqual(loadCommandHistory(storage), []);
    let history = [];
    for (let index = 0; index < commandHistoryLimit + 2; index++) {
        history = rememberCommand(history, { id: "test.command" + index, owner: "test" }, storage);
    }
    assert.equal(history.length, commandHistoryLimit);
    const oldest = history.at(-1);
    history = rememberCommand(history, oldest, storage);
    assert.deepEqual(history[0], oldest);
    assert.equal(history.length, commandHistoryLimit);
    assert.deepEqual(loadCommandHistory(storage), history);
    data.set(commandHistoryKey, JSON.stringify([{ id: "test.command", owner: "foreign" }, ...history]));
    assert.deepEqual(loadCommandHistory(storage), history);
});

test("function-key shortcuts are distinct from primary shortcuts and respect modal isolation", () => {
    const actions = new ActionRegistry(() => workbench, assert.fail);
    actions.register(entry("next-region", { binding: { key: "F6", noPrimary: true, editable: true } }));
    actions.register(entry("previous-region", { binding: { key: "F6", noPrimary: true, shift: true, editable: true } }));
    actions.register(entry("primary-region", { binding: { key: "F6" } }));
    const resolve = (options, context = workbench) => resolveShortcut(actions, key(options), context, false, false);
    assert.equal(resolve({ key: "F6", ctrlKey: false }), "test.next-region");
    assert.equal(resolve({ key: "F6", ctrlKey: false, shiftKey: true }), "test.previous-region");
    assert.equal(resolve({ key: "F6", ctrlKey: true }), "test.primary-region");
    assert.equal(resolve({ key: "F6", ctrlKey: false }, { layer: "modal", flags: ["modal"] }), undefined);
    assert.equal(formatShortcut({ key: "F6", noPrimary: true, shift: true }, false), "Shift+F6");
    assert.equal(resolve({ key: "a", ctrlKey: false }), undefined);
});

test("region navigation wraps and skips regions excluded from the visible list", () => {
    const visible = ["header", "editor", "footer"];
    assert.equal(nextRegion(visible, "header", 1), "editor");
    assert.equal(nextRegion(visible, "footer", 1), "header");
    assert.equal(nextRegion(visible, "header", -1), "footer");
    assert.equal(nextRegion(visible, "panel", -1), "footer");
    assert.equal(nextRegion([], undefined, 1), undefined);
});

test("dispatch revalidates the live context after the command center closes", async () => {
    let context = { layer: "command", flags: ["command", "workbench"] };
    let runs = 0;
    const actions = new ActionRegistry(() => context, () => {});
    actions.register(entry("open", { available: ({ layer }) => layer !== "modal", run: () => runs++ }));
    const invoke = (next) => actions.invoke({ id: "test.open" }, "", { beforeRun: async () => { context = next; } });
    assert.equal(await invoke({ layer: "modal", flags: ["modal"] }), false);
    assert.equal(runs, 0);
    context = { layer: "command", flags: ["command", "workbench"] };
    assert.equal(await invoke(workbench), true);
    assert.equal(runs, 1);
});

test("progressive search collapses identical results but preserves different owners and resources", async () => {
    const registry = new SearchRegistry();
    const item = { id: "one", title: "Open", resource: "a", action: { id: "test.open" } };
    registry.register(provider("a", () => [item]));
    registry.register(provider("b", () => [{ ...item, id: "two" }]));
    registry.register(provider("c", () => [{ ...item, resource: "b" }]));
    registry.register({ ...provider("d", () => [item]), id: "other.d", owner: "other" });
    let groups = [];
    const session = registry.session((value) => { groups = value; });
    session.query("open", ["test.a", "test.b", "test.c", "other.d"].map((id) => registry.lookup(id)));
    await pause();
    assert.equal(groups.flatMap(({ results }) => results).length, 3);
    assert.equal(groups.find(({ provider }) => provider.id === "test.b").results.length, 0);
    session.cancel();
});


test("search coalesces immediately settled providers and cancels queued publications", async () => {
    const registry = new SearchRegistry();
    registry.register(provider("first", () => [result("first")]));
    registry.register(provider("second", () => [result("second")]));
    registry.register(provider("third", () => [result("third")]));
    const providers = ["first", "second", "third"].map((id) => registry.lookup("test." + id));
    const batches = [];
    const session = registry.session((groups) => batches.push(groups));
    session.query("q", providers);
    assert.equal(batches.length, 1);
    assert.ok(batches[0].every(({ pending }) => pending));
    await pause();
    assert.equal(batches.length, 2);
    assert.ok(batches[1].every(({ pending }) => !pending));
    assert.equal(batches[1].flatMap(({ results }) => results).length, 3);

    session.query("cancelled", providers);
    session.cancel();
    await pause();
    assert.equal(batches.length, 3);
    assert.ok(batches[2].every(({ pending }) => pending));
});


test("search registry preserves partial batches and validates secondary actions", async () => {
    const searches = new SearchRegistry();
    searches.register(provider("details", () => ({
        partial: true,
        items: [
            { ...result("one"), action: { id: "test.open" }, detailAction: { id: "test.graph", args: { resource: "one" } } },
            { ...result("two"), action: { id: "test.open" }, detailAction: { id: "bad action" } },
        ],
    }), { limit: 2 }));
    let latest;
    const session = searches.session(groups => latest = groups);
    session.query("q", [searches.lookup("test.details")]);
    await pause();
    assert.equal(latest[0].partial, true);
    assert.deepEqual(latest[0].results[0].detailAction, { id: "test.graph", args: { resource: "one" } });
    assert.equal(latest[0].results[1].detailAction, undefined);
    assert.equal(latest[0].results[0].owner, "test");
    session.cancel();
});
