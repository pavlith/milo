import assert from "node:assert/strict";
import { test } from "node:test";
import { openObjectEditor } from "@milo-platform/workbench/editors/object-editor";
import { createEditorAnchors } from "../src/lib/modules/plugins/editor-anchors.ts";
import { EditorManager } from "@milo-platform/workbench/editors/manager";
import { serializeEditorWorkspace } from "@milo-platform/workbench/editors/persistence";
import { EditorRegistry } from "@milo-platform/workbench/editors/registry";
import { restoreWorkbench } from "@milo-platform/workbench/state";

const ownerId = "milo.test";
const singleton = { editorTypeId: ownerId + ".settings" };
const resource = (name = "alpha") => ({ editorTypeId: ownerId + ".sample", resource: name });
const renderer = () => {};
const load = async () => ({ default: renderer });

function fixture({ confirm = () => "cancel", save, discard, dispose, canRestore } = {}) {
    const registry = new EditorRegistry();
    const changes = new Map();
    const prompts = [];
    const failures = [];
    const disposeSingleton = registry.register({
        id: singleton.editorTypeId,
        ownerId,
        kind: "singleton",
        title: "Settings",
        restore: true,
        preview: false,
        load,
    });
    registry.register({
        id: resource().editorTypeId,
        ownerId,
        kind: "resource",
        title: "Sample",
        describe: (name) => (name === "missing" ? undefined : { title: name }),
        canRestore: canRestore ?? ((name) => ["alpha", "beta"].includes(name)),
        load,
        createSession: (tab, change) => {
            changes.set(tab.id, change);
            return { save, discard, dispose: () => dispose?.(tab.id) };
        },
    });
    const editor = new EditorManager(registry, undefined, {
        confirm: async (prompt) => {
            prompts.push(prompt);
            return confirm(prompt);
        },
        failed: (tab, operation) => failures.push([tab.id, operation]),
    });
    const report = (id, dirty = true) => {
        editor.context(id);
        changes.get(id)(dirty);
    };
    const tab = (id) => editor.state.groups.flatMap((group) => group.tabs).find((tab) => tab.id === id);
    const close = (id) => editor.close(tab(id).groupId, "self", id);
    return { editor, registry, report, close, tab, prompts, failures, disposeSingleton };
}

const ids = (group) => group.tabs.map((tab) => tab.id);

test("opening a message beside its Inbox preserves the source and reuses the message tab", () => {
    const { editor } = fixture();
    const inbox = editor.open(resource());
    assert.equal(editor.openBeside(resource("missing")), undefined);
    assert.equal(editor.state.groups.length, 1);
    const message = editor.openBeside(resource("beta"));
    assert.notEqual(message.groupId, inbox.groupId);
    assert.equal(editor.state.groups[0].activeId, inbox.id);
    editor.focusTab(inbox.id);
    assert.equal(editor.openBeside(resource("beta")).id, message.id);
    assert.equal(editor.state.groups[1].tabs.length, 1);
});

test("resource focus is group-scoped, new instances use distinct IDs, and singletons are workspace-wide", () => {
    const { editor } = fixture();
    const settings = editor.open(singleton);
    editor.split("horizontal");
    const [left, right] = editor.state.groups;
    assert.equal(editor.open(singleton, { groupId: right.id, newInstance: true }).id, settings.id);
    assert.equal(editor.focusedGroup.id, left.id);

    const one = editor.open(resource());
    const two = editor.open(resource("beta"));
    assert.equal(editor.open(resource()).id, one.id);
    const another = editor.open(resource(), { newInstance: true });
    const onRight = editor.open(resource(), { groupId: right.id });
    assert.equal(new Set([settings.id, one.id, two.id, another.id, onRight.id]).size, 5);
    assert.notEqual(one.id, one.editorTypeId);
    assert.equal(one.ownerId, ownerId);
    assert.equal(another.resource, one.resource);
    assert.equal(onRight.groupId, right.id);
});

test("only the eligible preview is replaced, and explicit open promotes an existing preview", () => {
    const disposed = [];
    const { editor, tab } = fixture({ dispose: (id) => disposed.push(id) });
    const defaultTab = editor.open(singleton, { preview: true });
    assert.equal(defaultTab.preview, false);
    const one = editor.open(resource(), { preview: true });
    editor.context(one.id);
    const two = editor.open(resource("beta"), { preview: true });
    assert.equal(tab(one.id), undefined);
    assert.deepEqual(disposed, [one.id]);
    assert.equal(editor.canReopen, false);
    assert.equal(tab(two.id).preview, true);
    assert.equal(editor.open(resource("beta")).preview, false);
    assert.equal(editor.open(resource("beta"), { preview: true }).id, two.id);
    assert.equal(tab(two.id).preview, false);
});

test("editing, pinning and explicit promotion protect previews", () => {
    const { editor, report, tab } = fixture();
    const one = editor.open(resource(), { preview: true });
    report(one.id);
    const two = editor.open(resource("beta"), { preview: true });
    assert.equal(tab(one.id).preview, false);
    assert.equal(tab(one.id).dirty, true);
    editor.pin(two.id, true);
    assert.equal(tab(two.id).preview, false);
    const three = editor.open(resource("third"), { preview: true });
    editor.promote(three.id);
    assert.equal(tab(three.id).preview, false);
    assert.equal(editor.focusedGroup.tabs.length, 3);
});

test("bulk close preserves pinned tabs and active close selects its previous neighbor or next at the start", async () => {
    const { editor, close } = fixture();
    const one = editor.open(singleton);
    const two = editor.open(resource());
    const three = editor.open(resource("beta"));
    editor.pin(two.id, true);
    editor.focusTab(one.id);
    await editor.close(one.groupId, "right", one.id);
    assert.deepEqual(ids(editor.focusedGroup), [two.id, one.id]);
    assert.equal(editor.focusedGroup.activeId, one.id);
    const four = editor.open(resource("beta"));
    await editor.close(one.groupId, "others", four.id);
    assert.deepEqual(ids(editor.focusedGroup), [two.id, four.id]);
    assert.equal(editor.focusedGroup.activeId, four.id);
    await close(four.id);
    assert.equal(editor.focusedGroup.activeId, two.id);

    const five = editor.open(three);
    await close(two.id);
    assert.equal(editor.focusedGroup.activeId, five.id);
    editor.pin(five.id, true);
    assert.equal(await editor.close(five.groupId, "all"), false);
    assert.equal(await close(five.id), true);
    assert.equal(editor.focusedGroup.activeId, null);
});

test("closing a dirty tab can cancel, save or discard through one lifecycle", async () => {
    let decision = "cancel";
    const operations = [];
    const { editor, report, close, tab, prompts } = fixture({
        confirm: () => decision,
        save: () => (operations.push("save"), true),
        discard: () => (operations.push("discard"), true),
        dispose: () => operations.push("dispose"),
    });

    const one = editor.open(resource());
    report(one.id);
    assert.equal(await close(one.id), false);
    assert.equal(tab(one.id).dirty, true);
    assert.equal(prompts[0].canSave, true);
    assert.deepEqual(operations, []);

    decision = "save";
    assert.equal(await close(one.id), true);
    assert.deepEqual(operations, ["save", "dispose"]);
    const two = editor.reopen();
    assert.notEqual(two.id, one.id);
    assert.equal(two.dirty, false);
    report(two.id);
    decision = "discard";
    assert.equal(await close(two.id), true);
    assert.deepEqual(operations, ["save", "dispose", "discard", "dispose"]);
});

test("save rejection or cancellation blocks the entire bulk close and skips deferred discards", async () => {
    let reject = true;
    let discards = 0;
    const { editor, report, tab, failures } = fixture({
        confirm: ({ tab }) => (tab.resource === "alpha" ? "discard" : "save"),
        save: async () => {
            if (reject) throw new Error("write failed");
            return false;
        },
        discard: () => (++discards, true),
    });
    const a = editor.open(resource());
    const b = editor.open(resource("beta"));
    report(a.id);
    report(b.id);
    for (const value of [true, false]) {
        reject = value;
        assert.equal(await editor.close(a.groupId, "all"), false);
        assert.deepEqual(ids(editor.focusedGroup), [a.id, b.id]);
        assert.equal(tab(b.id).dirty, true);
    }
    assert.equal(discards, 0);
    assert.deepEqual(failures, [
        [b.id, "save"],
        [b.id, "save"],
    ]);
});

test("a change while a save is in flight keeps the updated draft open", async () => {
    const { promise, resolve } = Promise.withResolvers();
    const { editor, report, close, tab } = fixture({ confirm: () => "save", save: () => promise });
    const { id } = editor.open(resource());
    report(id);
    const closing = close(id);
    await Promise.resolve();
    report(id);
    resolve(true);
    assert.equal(await closing, false);
    assert.equal(tab(id).dirty, true);
});

test("a cancelled bulk decision leaves all targets and pending discards intact", async () => {
    let discards = 0;
    const { editor, report } = fixture({
        confirm: ({ tab }) => (tab.resource === "alpha" ? "discard" : "cancel"),
        discard: () => (++discards, true),
    });
    const a = editor.open(resource());
    const b = editor.open(resource("beta"));
    report(a.id);
    report(b.id);
    assert.equal(await editor.close(a.groupId, "all"), false);
    assert.deepEqual(ids(editor.focusedGroup), [a.id, b.id]);
    assert.equal(discards, 0);
});

test("navigation, active tabs, previews and focus are independent in each group", () => {
    const { editor } = fixture();
    const settings = editor.open(singleton);
    editor.split("horizontal");
    const right = editor.focusedGroup;
    const one = editor.open(resource(), { preview: true });
    const two = editor.open(resource("beta"));
    assert.equal(editor.state.groups.length, 2);
    editor.navigate(1);
    assert.equal(editor.focusedGroup.activeId, one.id);
    editor.navigate(-1);
    assert.equal(editor.focusedGroup.activeId, two.id);

    editor.focusOtherGroup();
    assert.equal(editor.focusedGroup.activeId, settings.id);
    const leftPreview = editor.open(resource("beta"), { preview: true });
    assert.equal(leftPreview.preview, true);
    assert.equal(editor.state.groups[1].id, right.id);
    assert.equal(editor.state.groups[1].activeId, two.id);
    assert.equal(editor.state.groups[1].tabs[0].preview, true);
    editor.focusGroup(right.id);
    assert.equal(editor.focusedGroup.activeId, two.id);
    assert.notEqual(leftPreview.id, two.id);
});

test("moving and reordering preserve session, dirty and pinned state and the pinned prefix", () => {
    const { editor, report, tab } = fixture();
    const one = editor.open(resource());
    const two = editor.open(resource("beta"));
    const three = editor.open(resource("third"));
    editor.pin(one.id, true);
    report(one.id);
    editor.reorder(one.groupId, [three.id, one.id, two.id]);
    assert.deepEqual(ids(editor.focusedGroup), [one.id, three.id, two.id]);
    const state = editor.state;
    editor.reorder(one.groupId, [one.id, three.id, three.id]);
    assert.strictEqual(editor.state, state);
    editor.stepTab(three.id, 1);
    assert.deepEqual(ids(editor.focusedGroup), [one.id, two.id, three.id]);

    const context = editor.context(one.id);
    editor.moveToOtherGroup(one.id);
    assert.equal(editor.focusedGroup.activeId, one.id);
    assert.notEqual(tab(one.id).groupId, one.groupId);
    assert.equal(editor.state.groups[0].activeId, three.id);
    assert.equal(tab(one.id).dirty, true);
    assert.equal(tab(one.id).pinned, true);
    assert.strictEqual(editor.context(one.id), context);
    const preview = editor.open(resource("third"), { preview: true });
    const fromLeft = editor.open(resource("fourth"), { preview: true, groupId: one.groupId });
    editor.moveTab(fromLeft.id, preview.groupId, preview.id);
    assert.equal(tab(fromLeft.id).preview, false);
    assert.equal(tab(preview.id).preview, true);
    assert.deepEqual(ids(editor.focusedGroup), [one.id, fromLeft.id, preview.id]);
});

test("group close shares dirty protection and moves pinned tabs to the surviving group", async () => {
    let decision = "cancel";
    const { editor, report, tab } = fixture({ confirm: () => decision });
    const one = editor.open(resource());
    editor.pin(one.id, true);
    report(one.id);
    const dirty = editor.open(resource("beta"));
    report(dirty.id);
    editor.split("horizontal");
    const survivor = editor.focusedGroup.id;
    assert.equal(await editor.closeGroup(one.groupId), false);
    assert.equal(editor.state.groups.length, 2);
    decision = "discard";
    assert.equal(await editor.closeGroup(one.groupId), true);
    assert.equal(editor.focusedGroup.id, survivor);
    assert.equal(editor.state.groups.length, 1);
    assert.equal(tab(dirty.id), undefined);
    assert.equal(tab(one.id).groupId, survivor);
    assert.equal(tab(one.id).dirty, true);
    assert.equal(tab(one.id).pinned, true);
    assert.equal(await editor.closeGroup(survivor), false);
});

test("reopen targets the focused group, keeps pins, skips stale entries and bounds history", async () => {
    const { editor, registry, close, disposeSingleton } = fixture();
    const pinned = editor.open(resource());
    editor.pin(pinned.id, true);
    await close(pinned.id);
    const settings = editor.open(singleton);
    await close(settings.id);
    disposeSingleton();
    assert.equal(registry.get(singleton.editorTypeId), undefined);
    editor.split("horizontal");
    const reopened = editor.reopen();
    assert.equal(reopened.groupId, editor.state.groups[1].id);
    assert.equal(reopened.pinned, true);
    assert.notEqual(reopened.id, pinned.id);
    assert.equal(editor.canReopen, false);

    for (let index = 0; index < 25; index++) {
        const { id } = editor.open(resource(String(index)));
        await close(id);
    }
    const restored = Array.from({ length: 20 }, () => editor.reopen()?.resource);
    assert.deepEqual(
        restored,
        Array.from({ length: 20 }, (_, index) => String(24 - index))
    );
    assert.equal(editor.reopen(), undefined);
});

test("shutdown protects pinned and inactive editors and keeps the restorable layout", async () => {
    let decision = "cancel";
    let calls = 0;
    const { editor, report, prompts } = fixture({ confirm: () => decision, save: () => true });
    const pinned = editor.open(resource());
    editor.pin(pinned.id, true);
    report(pinned.id);
    editor.split("horizontal");
    const right = editor.open(resource("beta"));
    report(right.id);
    const approve = async () => ++calls;
    assert.equal(await editor.requestShutdown(approve), false);
    assert.equal(calls, 0);
    assert.equal(prompts[0].tab.id, pinned.id);
    decision = "save";
    assert.equal(await editor.requestShutdown(approve), true);
    assert.equal(calls, 1);
    assert.equal(editor.state.groups.length, 2);
    assert.equal(editor.state.groups[0].tabs[0].pinned, true);
    assert.equal(editor.state.groups[0].tabs[0].dirty, false);
    assert.equal(editor.open(singleton), undefined);
});

test("registry ownership, disposal and close protection compose for future owner cleanup", async () => {
    let decision = "cancel";
    const { editor, registry, report, disposeSingleton } = fixture({ confirm: () => decision });
    const entry = registry.get(singleton.editorTypeId);
    assert.throws(() => registry.register(entry), /already registered/);
    assert.throws(() => registry.register({ ...entry, ownerId: "different" }), /namespaced/);
    const other = registry.register({ ...entry, id: "another.owner.view", ownerId: "another.owner" });
    const tab = editor.open(resource());
    report(tab.id);
    assert.equal(await editor.closeOwner(ownerId), false);
    assert.equal(editor.focusedGroup.activeId, tab.id);
    decision = "discard";
    assert.equal(await editor.closeOwner(ownerId), true);
    registry.removeOwner(ownerId);
    assert.equal(editor.open(resource()), undefined);
    assert.ok(registry.get("another.owner.view"));
    registry.register(entry);
    disposeSingleton();
    assert.ok(registry.get(singleton.editorTypeId));
    other();
    assert.equal(registry.get("another.owner.view"), undefined);
});

test("renderer loads lazily, shares successful resolutions and can retry a missing renderer", async () => {
    const { registry } = fixture();
    let loads = 0;
    const dispose = registry.register({
        ...registry.get(singleton.editorTypeId),
        id: ownerId + ".broken",
        load: async () => ({ default: loads++ === 0 ? undefined : renderer }),
    });
    const entry = registry.get(ownerId + ".broken");
    assert.equal(loads, 0);
    await assert.rejects(registry.resolveRenderer(entry), /unavailable/);
    const retry = registry.resolveRenderer(entry);
    assert.strictEqual(registry.resolveRenderer(entry), retry);
    assert.strictEqual(await retry, renderer);
    assert.equal(loads, 2);
    dispose();
    await assert.rejects(registry.resolveRenderer(entry), /unavailable/);
});

test("the current workspace stores only registration-supported editor metadata", () => {
    const { registry, editor, report } = fixture();
    const first = editor.open(resource());
    editor.pin(first.id, true);
    report(first.id);
    editor.split("horizontal");
    const last = editor.open(resource("beta"), { preview: true });
    editor.open(resource("temporary"));
    editor.focusTab(last.id);
    const saved = serializeEditorWorkspace(editor.state, registry);
    const serialized = JSON.stringify({ version: 3, editor: saved });
    assert.doesNotMatch(serialized, /dirty|title|icon|temporary/);
    const restored = restoreWorkbench(JSON.parse(serialized), registry, singleton);
    assert.equal(restored.focusedGroupId, last.groupId);
    assert.equal(restored.groups[1].activeId, last.id);
    assert.equal(restored.groups[1].tabs[1].preview, true);
    assert.equal(restored.groups[0].tabs[0].dirty, false);
    assert.equal(restored.groups[0].tabs[0].pinned, true);
});

test("invalid workspace recovers safely from duplicate IDs, missing types and unavailable resources", () => {
    const { registry } = fixture({ canRestore: () => true });
    const available = { id: "available", ownerId, ...resource(), title: "malformed", preview: true };
    const settings = { id: "settings", ownerId, ...singleton, preview: true };
    const result = restoreWorkbench(
        {
            version: 3,
            editor: {
                focusedGroupId: "unknown",
                groups: [
                    null,
                    {
                        id: "first",
                        activeId: "lost",
                        tabs: [
                            available,
                            { ...available, id: "second-preview", resource: "beta" },
                            { ...available, id: "lost", resource: "missing" },
                            { ...available, id: "foreign", ownerId: "foreign" },
                            { ...available, id: "unknown", editorTypeId: "missing.type" },
                            settings,
                        ],
                    },
                    { id: "first", tabs: [] },
                    { id: "second", tabs: [available, { ...settings, id: "copy" }] },
                    { id: "third", tabs: [] },
                ],
            },
        },
        registry,
        singleton
    );
    assert.equal(result.focusedGroupId, "first");
    assert.deepEqual(result.groups.map(ids), [["available", "second-preview", "settings"]]);
    assert.equal(result.groups[0].activeId, "available");
    assert.equal(result.groups[0].tabs[0].title, "alpha");
    assert.deepEqual(
        result.groups[0].tabs.map(({ preview }) => preview),
        [true, false, false]
    );
    assert.equal(
        restoreWorkbench({ version: 99 }, registry, singleton).groups[0].tabs[0].editorTypeId,
        singleton.editorTypeId
    );
});

test("closing the last tab collapses a populated split but keeps an explicitly opened empty group", async () => {
    const { editor, close } = fixture();
    const left = editor.open(singleton);
    editor.split("horizontal");
    const right = editor.focusedGroup.id;
    assert.equal(editor.state.groups.length, 2);
    assert.equal(editor.focusedGroup.tabs.length, 0);
    const tab = editor.open(resource());
    assert.equal(tab.groupId, right);
    assert.equal(await close(tab.id), true);
    assert.equal(editor.state.groups.length, 1);
    assert.equal(editor.focusedGroup.activeId, left.id);
    assert.equal(await close(left.id), true);
    assert.equal(editor.state.groups.length, 1);
    assert.equal(editor.focusedGroup.tabs.length, 0);
});

test("moving the last tab removes its source group without disposing the session", () => {
    const { editor, report, tab } = fixture();
    const first = editor.open(singleton);
    editor.split("horizontal");
    const moved = editor.open(resource());
    report(moved.id);
    const session = editor.context(moved.id);
    editor.moveToOtherGroup(moved.id);
    assert.equal(editor.state.groups.length, 1);
    assert.equal(editor.focusedGroup.id, first.groupId);
    assert.equal(editor.focusedGroup.activeId, moved.id);
    assert.equal(tab(moved.id).dirty, true);
    assert.strictEqual(editor.context(moved.id), session);
});

test("merging groups preserves dirty pinned tabs, sessions and a single preview", () => {
    const { editor, report, tab } = fixture();
    const pinned = editor.open(resource("alpha"));
    editor.pin(pinned.id, true);
    report(pinned.id);
    const session = editor.context(pinned.id);
    editor.open(resource("beta"), { preview: true });
    editor.split("horizontal");
    const right = editor.open(resource("gamma"), { preview: true });
    const target = editor.focusedGroup.id;
    assert.equal(editor.mergeGroups(), true);
    assert.equal(editor.state.groups.length, 1);
    assert.equal(editor.focusedGroup.id, target);
    assert.equal(editor.focusedGroup.activeId, right.id);
    assert.equal(editor.focusedGroup.tabs.filter((tab) => tab.preview).length, 1);
    assert.equal(tab(pinned.id).dirty, true);
    assert.equal(editor.focusedGroup.tabs[0].id, pinned.id);
    assert.strictEqual(editor.context(pinned.id), session);
});

test("workspace restoration drops empty splits and retains at least one group", () => {
    const { editor, registry } = fixture();
    const left = editor.open(singleton);
    editor.split("horizontal");
    const restored = restoreWorkbench(
        { version: 3, editor: serializeEditorWorkspace(editor.state, registry) }, registry
    );
    assert.equal(restored.groups.length, 1);
    assert.equal(restored.focusedGroupId, left.groupId);
    const empty = restoreWorkbench({
        version: 3, editor: { groups: [{ id: "one", tabs: [] }, { id: "two", tabs: [] }] }
    }, registry);
    assert.equal(empty.groups.length, 1);
    assert.equal(empty.groups[0].tabs.length, 0);
});

test("MRU navigation cycles a stable order until the modifier is released", () => {
    const { editor } = fixture();
    const a = editor.open(resource("alpha"));
    const b = editor.open(resource("beta"));
    const c = editor.open(resource("gamma"));
    editor.focusTab(a.id);
    editor.navigate(1);
    assert.equal(editor.focusedGroup.activeId, c.id);
    editor.navigate(1);
    assert.equal(editor.focusedGroup.activeId, b.id);
    editor.navigate(-1);
    assert.equal(editor.focusedGroup.activeId, c.id);
    editor.endNavigation();
    editor.navigate(1);
    assert.equal(editor.focusedGroup.activeId, b.id);
    editor.endNavigation();
    editor.focusTab(a.id);
    editor.navigate(1);
    assert.equal(editor.focusedGroup.activeId, b.id);
});

test("MRU navigation skips closed tabs and stays within the focused group", async () => {
    const { editor, close } = fixture();
    const a = editor.open(resource("alpha"));
    const b = editor.open(resource("beta"));
    const c = editor.open(resource("gamma"));
    editor.focusTab(a.id);
    await close(c.id);
    editor.navigate(1);
    assert.equal(editor.focusedGroup.activeId, b.id);
    editor.split("horizontal");
    const right = editor.focusedGroup.id;
    const d = editor.open(resource("delta"));
    editor.navigate(1);
    assert.equal(editor.focusedGroup.id, right);
    assert.notEqual(editor.focusedGroup.activeId, d.id);
    assert.notEqual(editor.focusedGroup.activeId, a.id);
});

test("group maximization is temporary, preserves tabs and clears when the other group receives focus", () => {
    const { editor, registry } = fixture();
    const left = editor.open(singleton);
    editor.split("horizontal");
    const right = editor.open(resource());
    const session = editor.context(right.id);
    assert.equal(editor.toggleMaximizeGroup(right.groupId), true);
    assert.equal(editor.state.maximizedGroupId, right.groupId);
    assert.equal(editor.state.groups.length, 2);
    assert.strictEqual(editor.context(right.id), session);
    assert.doesNotMatch(JSON.stringify(serializeEditorWorkspace(editor.state, registry)), /maximizedGroupId/);
    assert.equal(editor.toggleMaximizeGroup(right.groupId), true);
    assert.equal(editor.state.maximizedGroupId, undefined);
    editor.toggleMaximizeGroup(right.groupId);
    editor.focusTab(left.id);
    assert.equal(editor.state.maximizedGroupId, undefined);
    editor.toggleMaximizeGroup(left.groupId);
    editor.mergeGroups();
    assert.equal(editor.state.maximizedGroupId, undefined);
    assert.equal(editor.state.groups.length, 1);
    assert.equal(editor.toggleMaximizeGroup(left.groupId), false);
    assert.strictEqual(editor.context(right.id), session);
});

test("resource title updates preserve tab identity and remain owner and resource scoped", async () => {
    const { editor, tab, close } = fixture();
    const inbox = editor.open(resource());
    const sent = editor.open(resource("beta"));
    assert.equal(editor.setResourceTitle(inbox, { en: "Inbox", ru: "Входящие" }), true);
    assert.equal(editor.setResourceTitle(sent, { en: "Sent", ru: "Отправленные" }), true);
    assert.deepEqual(tab(inbox.id).title, { en: "Inbox", ru: "Входящие" });
    assert.deepEqual(tab(sent.id).title, { en: "Sent", ru: "Отправленные" });
    assert.equal(editor.open(resource("beta")).id, sent.id);
    assert.equal(editor.setResourceTitle({ ...sent, ownerId: "other.plugin" }, { en: "Wrong" }), false);
    assert.equal(editor.setResourceTitle({ ...sent, resource: "alpha" }, { en: "Wrong" }), false);
    assert.equal(editor.setResourceTitle(sent, { en: "x".repeat(161) }), false);
    assert.equal(editor.setResourceTitle(sent, { en: "Bad\nlabel" }), false);
    assert.equal(editor.setResourceTitle(sent, { en: "Valid", extra: true }), false);
    const fixed = editor.open(singleton);
    assert.equal(editor.setResourceTitle(fixed, { en: "Wrong" }), false);
    await close(sent.id);
    assert.equal(editor.setResourceTitle(sent, { en: "Stale" }), false);
});

test("resource icons update independently and survive title-only changes", () => {
    const { editor, tab } = fixture();
    const inbox = editor.open(resource());
    const sent = editor.open(resource("beta"));
    const inboxIcon = () => {};
    const sentIcon = () => {};
    assert.equal(editor.setResourceTitle(inbox, { en: "Inbox" }, inboxIcon), true);
    assert.equal(editor.setResourceTitle(sent, { en: "Sent" }, sentIcon), true);
    assert.equal(tab(inbox.id).icon, inboxIcon);
    assert.equal(tab(sent.id).icon, sentIcon);
    assert.equal(editor.setResourceTitle(sent, { en: "Sent", ru: "Отправленные" }), true);
    assert.equal(tab(sent.id).icon, sentIcon);
    assert.equal(editor.setResourceTitle(sent, { en: "Sent", ru: "Отправленные" }, inboxIcon), true);
    assert.equal(tab(sent.id).icon, inboxIcon);
    assert.equal(editor.setResourceTitle({ ...sent, ownerId: "other.plugin" }, { en: "Wrong" }, sentIcon), false);
    assert.equal(tab(sent.id).icon, inboxIcon);
});

test("resource dirty state stays scoped and protects a resource tab from close", async () => {
    const { editor, tab, close, prompts } = fixture();
    const draft = editor.open(resource(), { preview: true });
    const other = editor.open(resource("beta"));
    assert.equal(editor.setResourceDirty(draft, true), true);
    assert.equal(tab(draft.id).dirty, true);
    assert.equal(tab(draft.id).preview, false);
    assert.equal(tab(other.id).dirty, false);
    assert.equal(editor.setResourceDirty({...draft, ownerId:"other"}, false), false);
    assert.equal(editor.setResourceDirty({...draft, resource:"other"}, false), false);
    assert.equal(editor.setResourceDirty(draft, "false"), false);
    assert.equal(await close(draft.id), false);
    assert.equal(prompts.length, 1);
    assert.equal(editor.setResourceDirty(draft, false), true);
    assert.equal(await close(draft.id), true);
});

test("object editor uses owned registrations and preserves existing resource tabs", () => {
    const { editor, registry } = fixture();
    assert.equal(openObjectEditor(editor, "other.owner", resource()), undefined);
    assert.equal(openObjectEditor(editor, ownerId, resource("missing"), "beside"), undefined);
    assert.equal(openObjectEditor(editor, ownerId, resource(), "existing-resource"), undefined);
    assert.equal(editor.state.groups.length, 1);
    const first = openObjectEditor(editor, ownerId, resource());
    assert.ok(first);
    const second = openObjectEditor(editor, ownerId, resource("beta"), "beside");
    assert.ok(second);
    assert.notEqual(first.groupId, second.groupId);
    assert.equal(openObjectEditor(editor, ownerId, resource(), "beside").id, first.id);
    assert.equal(openObjectEditor(editor, ownerId, resource("beta"), "existing-resource").id, second.id);
    assert.equal(editor.state.groups.flatMap(group => group.tabs).length, 2);
    assert.equal(openObjectEditor(editor, ownerId, resource(), "reuse-resource").id, first.id);
    registry.removeOwner(ownerId);
    assert.equal(openObjectEditor(editor, ownerId, resource()), undefined);
});

test("deep-link anchor reuses a dirty resource tab without altering its identity", () => {
    const { editor, report } = fixture();
    const source = editor.open(resource("alpha"));
    const target = editor.openBeside(resource("beta"));
    report(target.id);
    editor.focusTab(source.id);
    const opened = openObjectEditor(editor, ownerId, resource("beta"), "reuse-resource");
    assert.equal(opened.id, target.id);
    const anchors = createEditorAnchors();
    const values = [];
    anchors.publish(editor.context(opened.id), "block-1");
    anchors.subscribe(editor.context(target.id), value => values.push(value.value));
    assert.deepEqual(values, ["block-1"]);
    assert.equal(editor.focusedGroup.id, target.groupId);
    assert.equal(editor.focusedGroup.tabs[0].dirty, true);
    assert.equal(editor.focusedGroup.tabs[0].resource, "beta");
    assert.equal(editor.state.groups.flatMap(group => group.tabs).length, 2);
});

test("canonical draft promotion keeps tab identity, context and dirty protection", () => {
    const registry = new EditorRegistry();
    registry.register({
        id: resource().editorTypeId, ownerId, kind: "resource", title: "Documents",
        describe: name => ({ title: name }), canRestore: () => true, load,
    });
    const editor = new EditorManager(registry);
    const draft = editor.open(resource("new:alpha"));
    const context = editor.context(draft.id);
    editor.pin(draft.id, true);
    assert.equal(editor.setResourceTitle(draft, { en: "Saved document" }), true);
    assert.equal(editor.setResourceDirty(draft, true), true);
    assert.equal(editor.canonicalizeDraft(draft, "beta"), undefined);
    assert.equal(editor.canonicalizeDraft({ ...draft, ownerId: "foreign.owner" }, "alpha"), undefined);
    const promoted = editor.canonicalizeDraft(draft, "alpha");
    assert.equal(promoted.id, draft.id);
    assert.equal(promoted.resource, "alpha");
    assert.equal(promoted.pinned, true);
    assert.equal(promoted.dirty, true);
    assert.equal(promoted.title.en, "Saved document");
    assert.equal(editor.context(promoted.id), context);
    assert.equal(editor.setResourceDirty(draft, false), false);
    assert.equal(editor.setResourceDirty(promoted, false), true);
    assert.equal(openObjectEditor(editor, ownerId, resource("alpha"), "reuse-resource").id, draft.id);
    assert.equal(editor.focusedGroup.tabs.length, 1);
    const snapshot = serializeEditorWorkspace(editor.state, registry);
    assert.equal(snapshot.groups[0].tabs[0].resource, "alpha");
});

test("canonical promotion refuses a collision across groups without closing either draft", () => {
    const registry = new EditorRegistry();
    registry.register({
        id: resource().editorTypeId, ownerId, kind: "resource", title: "Documents",
        describe: name => ({ title: name }), load,
    });
    const editor = new EditorManager(registry);
    const draft = editor.open(resource("new:alpha"));
    const canonical = editor.openBeside(resource("alpha"));
    editor.setResourceDirty(canonical, true);
    assert.equal(editor.canonicalizeDraft(draft, "alpha"), undefined);
    assert.equal(editor.state.groups.flatMap(group => group.tabs).length, 2);
    assert.equal(editor.focusedGroup.tabs[0].dirty, true);
    assert.equal(editor.state.groups[0].tabs[0].resource, "new:alpha");
});

test("nested horizontal and vertical groups preserve unrelated tabs, sessions and measured topology", async () => {
    const { editor, registry } = fixture({ confirm: () => "discard" });
    const a = editor.open(resource());
    const session = editor.context(a.id);
    editor.split("horizontal");
    const second = editor.focusedGroup.id;
    editor.split("vertical");
    const third = editor.focusedGroup.id;
    assert.equal(editor.state.groups.length, 3);
    assert.equal(editor.layout.root.direction, "horizontal");
    const nested = editor.layout.root.children[1];
    assert.equal(nested.direction, "vertical");
    editor.captureLayout(nested.id, nested.children.map(child => child.id), [30, 70], 400);
    assert.deepEqual(editor.layout.root.children[1].children.map(child => child.size.value), [30, 70]);
    let updates = 0;
    const stop = editor.subscribe(() => updates++);
    editor.captureLayout(nested.id, nested.children.map(child => child.id), [30, 70], 400);
    assert.equal(updates, 1, "unchanged measurements must not publish recursively");
    stop();
    const other = editor.open(resource("beta"));
    editor.moveTab(a.id, second);
    assert.ok(editor.state.groups.find(group => group.id === third).tabs.some(tab => tab.id === other.id));
    assert.strictEqual(editor.context(a.id), session);
    const saved = serializeEditorWorkspace(editor.state, registry);
    const restored = restoreWorkbench({ version: 3, editor: saved }, registry);
    assert.equal(restored.groups.length, 2);
    assert.deepEqual(restored.layout, saved.layout);
    editor.pin(other.id, true);
    assert.equal(await editor.closeGroup(third), true);
    assert.ok(editor.focusedGroup.tabs.some(tab => tab.id === other.id && tab.pinned));
    assert.strictEqual(editor.context(a.id), session);
});

test("merge collects every group without disposing sessions or creating multiple previews", () => {
    const { editor } = fixture();
    const a = editor.open(resource(), { preview: true });
    editor.split("horizontal");
    editor.open(resource("beta"), { preview: true });
    editor.split("vertical");
    const c = editor.open(resource("gamma"), { preview: true });
    const session = editor.context(c.id);
    const before = editor.state.groups.flatMap(group => group.tabs).map(tab => tab.id).sort();
    assert.equal(editor.mergeGroups(a.groupId), true);
    assert.deepEqual(editor.focusedGroup.tabs.map(tab => tab.id).sort(), before);
    assert.equal(editor.focusedGroup.tabs.filter(tab => tab.preview).length, 1);
    assert.strictEqual(editor.context(c.id), session);
    assert.equal(editor.layout.root.kind, "region");
});

test("restoration rejects foreign or malformed editor topology atomically", () => {
    const { editor, registry } = fixture();
    editor.open(resource());
    editor.split("horizontal");
    const snapshot = serializeEditorWorkspace(editor.state, registry);
    snapshot.layout.root.children[1].id = "foreign";
    const result = restoreWorkbench({ version: 3, editor: snapshot }, registry);
    assert.equal(result.groups.length, 1);
    assert.equal(result.groups[0].tabs.length, 0);
});
