import assert from "node:assert/strict";
import { test } from "node:test";
import { get } from "svelte/store";
import { projectService } from "../src/lib/modules/backend-store.ts";
import { createAndroidAdapter } from "../src/lib/platform/mobile/adapter.ts";
import { verifiedClipboard } from "../src/lib/platform/mobile/clipboard.ts";
import {
    documentExporter,
    documentPicker,
    documentShare,
    maxDocumentBytes,
    selectFile,
} from "../src/lib/platform/mobile/documents.ts";
import { createMobileLifecycle } from "../src/lib/platform/mobile/lifecycle.ts";

const request = () => new AbortController().signal;
const settle = () => new Promise((resolve) => setImmediate(resolve));

test("unavailable native features stay absent and clipboard writes require read-back", async () => {
    const env = {
        storage: () => ({}),
        systemTheme: Object.assign(new EventTarget(), { matches: false }),
        applyTheme() {},
    };
    const platform = createAndroidAdapter(env, {});
    assert.equal(platform.native, null);
    assert.equal(platform.navigation.nativeBack, null);
    assert.equal(documentExporter({}, request()), null);
    assert.equal(documentShare({}, request()), null);

    let clipboardValue = "stale";
    let updates = 0;
    const lifetime = new AbortController();
    const clipboard = verifiedClipboard(
        {
            async SetText(text) {
                if (++updates > 1) clipboardValue = text;
            },
            async Text() {
                return clipboardValue;
            },
        },
        lifetime.signal
    );
    await assert.rejects(clipboard.writeText("one", request()), /not confirmed/);
    await clipboard.writeText("two", request());
    assert.equal(clipboardValue, "two");
    lifetime.abort();
    await assert.rejects(clipboard.writeText("three", request()), { name: "AbortError" });
    assert.equal(updates, 2);
    platform.dispose();
});

test("mobile resume reconciles revisions and disposal cancels old shell subscriptions", async () => {
    const windowState = Object.assign(new EventTarget(), { visibilityState: "visible" });
    const resume = new Set();
    function listenActivity(receive) {
        resume.add(receive);
        return () => resume.delete(receive);
    }

    let revision = 1;
    const listeners = new Set();
    let pending;
    const service = {
        async connect() {
            return {
                List() {
                    const snapshot = { revision };
                    return {
                        cancelOn: (signal) =>
                            pending
                                ? pending.promise.then(() => {
                                      signal.throwIfAborted();
                                      return snapshot;
                                  })
                                : Promise.resolve(snapshot),
                    };
                },
            };
        },
        onChanged(receive) {
            listeners.add(receive);
            return () => listeners.delete(receive);
        },
    };

    const shell = new AbortController();
    const lifecycle = createMobileLifecycle(windowState, listenActivity, shell.signal);
    const applied = [];
    const projection = projectService(
        service,
        (_current, change) => change,
        (delta) => applied.push(delta),
        0,
        lifecycle
    );
    const stop = projection.subscribe(() => {});
    await settle();
    assert.equal(get(projection).value.revision, 1);
    assert.equal(listeners.size, 1);

    // System pickers and transient Activities may pause the native Activity
    // before WebView visibility changes. Stop presentation work immediately.
    for (const receive of resume) receive(false);
    assert.equal(get(lifecycle.visible), false);
    assert.equal(listeners.size, 0);
    windowState.dispatchEvent(new Event("visibilitychange"));
    assert.equal(listeners.size, 0, "a visible but paused WebView must not reconnect");
    revision = 2;
    for (const receive of resume) receive(true);
    await settle();
    assert.equal(get(projection).value.revision, 2);
    assert.equal(listeners.size, 1);

    windowState.visibilityState = "hidden";
    windowState.dispatchEvent(new Event("visibilitychange"));
    assert.equal(listeners.size, 0);
    revision = 3;
    windowState.visibilityState = "visible";
    windowState.dispatchEvent(new Event("visibilitychange"));
    await settle();
    assert.equal(get(projection).value.revision, 3);

    revision = 6;
    for (const receive of resume) receive(true);
    await settle();
    assert.equal(get(projection).value.revision, 6);
    assert.deepEqual(applied, [], "snapshots never replay old deltas");

    revision = 9;
    pending = Promise.withResolvers();
    for (const receive of resume) receive(true);
    await settle();
    shell.abort();
    assert.equal(listeners.size, 0);
    assert.equal(resume.size, 0);
    pending.resolve();
    await settle();
    assert.equal(get(projection).value.revision, 6);
    stop();

    const next = new AbortController();
    const replacement = createMobileLifecycle(windowState, listenActivity, next.signal);
    const current = projectService(service, (_current, change) => change, undefined, 0, replacement);
    const disconnect = current.subscribe(() => {});
    await settle();
    assert.equal(get(current).value.revision, 9);
    assert.equal(listeners.size, 1);
    disconnect();
    next.abort();
    assert.equal(resume.size, 0);
});

test("Android document handles are bounded, cancellable and contain no filesystem path", async () => {
    const lifetime = new AbortController();
    const sample = selectFile(new File(["hello"], "greeting.txt", { type: "text/plain" }), lifetime.signal);
    assert.equal(sample.name, "greeting.txt");
    assert.equal(sample.mediaType, "text/plain");
    assert.equal("path" in sample, false);
    assert.equal(new TextDecoder().decode(await sample.read(request())), "hello");
    assert.throws(() => selectFile({ size: maxDocumentBytes + 1 }, lifetime.signal), RangeError);

    const falseSize = selectFile(
        {
            size: 1,
            name: "../someone-else",
            stream: () =>
                new ReadableStream({
                    start(controller) {
                        controller.enqueue(new Uint8Array(maxDocumentBytes + 1));
                    },
                }),
        },
        lifetime.signal
    );
    assert.equal(falseSize.name, "document");
    await assert.rejects(falseSize.read(request()), RangeError);

    let cancelled = false;
    const waiting = selectFile(
        {
            size: 1,
            name: "waiting",
            stream: () =>
                new ReadableStream({
                    cancel() {
                        cancelled = true;
                    },
                }),
        },
        lifetime.signal
    );
    const reading = waiting.read(request());
    lifetime.abort();
    await assert.rejects(reading, { name: "AbortError" });
    assert.equal(cancelled, true);
    await assert.rejects(sample.read(request()), { name: "AbortError" });
});

test("Android document picker ignores cancelled results before allowing another picker", async () => {
    let input;
    const document = {
        body: { append() {} },
        createElement() {
            input = Object.assign(new EventTarget(), {
                click() {},
                remove() {
                    this.removed = true;
                },
            });
            return input;
        },
    };
    const lifetime = new AbortController();
    const select = documentPicker(document, lifetime.signal);
    const first = new AbortController();
    const result = select(first.signal);
    first.abort();
    await assert.rejects(result, { name: "AbortError" });
    await assert.rejects(select(request()), /already open/);
    input.files = [new File(["late"], "late.txt")];
    input.dispatchEvent(new Event("change"));
    assert.equal(input.removed, true);

    const second = select(request());
    input.dispatchEvent(new Event("cancel"));
    assert.equal(await second, null);

    const stale = select(request());
    lifetime.abort();
    await assert.rejects(stale, { name: "AbortError" });
    assert.equal(input.removed, true);
});

test("optional native export and share use bounded bytes and report failures", async () => {
    const content = { name: "mail.txt", mediaType: "text/plain", bytes: new Uint8Array([42]) };
    let written,
        committed = false;
    const save = documentExporter(
        {
            async showSaveFilePicker({ suggestedName }) {
                assert.equal(suggestedName, "mail.txt");
                return {
                    async createWritable() {
                        return {
                            async write(bytes) {
                                written = bytes;
                            },
                            async close() {
                                committed = true;
                            },
                            async abort() {},
                        };
                    },
                };
            },
        },
        request()
    );
    await assert.rejects(save({ ...content, name: "../private" }, request()), TypeError);
    const saving = save(content, request());
    content.bytes[0] = 4;
    await saving;
    assert.equal(written[0], 42);
    assert.equal(committed, true);

    const share = documentShare(
        {
            canShare: ({ text }) => !!text,
            async share() {
                throw new DOMException("User cancelled", "AbortError");
            },
        },
        request()
    );
    await assert.rejects(share({ file: content }, request()), { name: "NotSupportedError" });
    await assert.rejects(share({ text: "hello" }, request()), { name: "AbortError" });
});

test("native pause and document visibility cooperate regardless of event ordering", () => {
    const document = Object.assign(new EventTarget(), { visibilityState: "visible" });
    const callbacks = new Set();
    const lifetime = new AbortController();
    const listen = (receive) => {
        callbacks.add(receive);
        return () => callbacks.delete(receive);
    };
    const activity = (resumed) => { for (const receive of callbacks) receive(resumed); };
    const visibility = (state) => {
        document.visibilityState = state;
        document.dispatchEvent(new Event("visibilitychange"));
    };
    const lifecycle = createMobileLifecycle(document, listen, lifetime.signal);
    const states = [];
    const stop = lifecycle.visible.subscribe((value) => states.push(value));
    let refreshes = 0;
    lifecycle.onResume(() => refreshes++);
    activity(false);
    visibility("hidden");
    visibility("visible");
    assert.equal(get(lifecycle.visible), false);
    activity(true);
    assert.equal(get(lifecycle.visible), true);
    visibility("hidden");
    activity(false);
    activity(true);
    assert.equal(get(lifecycle.visible), false);
    visibility("visible");
    assert.equal(get(lifecycle.visible), true);
    activity(true);
    assert.equal(refreshes, 1, "an already-visible resume refreshes the projection");
    lifetime.abort();
    assert.deepEqual(states, [true, false, true, false, true, false]);
    assert.equal(callbacks.size, 0);
    stop();

    const disposed = createMobileLifecycle(document, listen, lifetime.signal);
    assert.equal(get(disposed.visible), false);
    assert.equal(callbacks.size, 0, "an aborted lifetime must not register listeners");
});
