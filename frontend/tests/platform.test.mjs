import assert from "node:assert/strict";
import { test } from "node:test";
import { get } from "svelte/store";
import { createDesktopAdapter } from "../src/lib/platform/desktop/adapter.ts";
import { detectPlatform } from "../src/lib/platform/detect.ts";
import { createAndroidAdapter } from "../src/lib/platform/mobile/adapter.ts";
import { loadWorkbench, workbenchStorageKey, workspacePersistence } from "@milo-platform/workbench/state";
import { createWorkbenchRuntime } from "@milo-platform/workbench/shared/runtime";

function environment() {
    const values = new Map();
    const systemTheme = Object.assign(new EventTarget(), { matches: false });
    const applied = [];
    return {
        systemTheme,
        applied,
        applyTheme: (color) => applied.push(color),
        storage: () => ({
            getItem: (key) => values.get(key) ?? null,
            setItem: (key, value) => values.set(key, value),
            removeItem: (key) => values.delete(key),
        }),
    };
}

function channel() {
    const listeners = new Set();
    return {
        on(receive) {
            listeners.add(receive);
            return () => listeners.delete(receive);
        },
        emit(data) {
            for (const receive of listeners) receive(data);
        },
        get size() {
            return listeners.size;
        },
    };
}

const info = { os: "android", arch: "arm64", version: "0.0.1", storageOK: true };
const delay = () => new Promise((resolve) => setImmediate(resolve));
const request = () => new AbortController().signal;
const runtimeOptions = { context: () => ({ layer: "workbench", flags: [] }), report() {} };

function androidHost() {
    const events = channel();
    let sequence = 0;
    return {
        events,
        probe: async () => info,
        emitProbe: async () => {},
        onProbe: events.on,
        nonce: () => "nonce-" + ++sequence,
    };
}

function desktopHost() {
    const closes = channel();
    const maximized = channel();
    const approvals = [];
    const quit = async () => {};
    return {
        closes,
        maximized,
        approvals,
        quit,
        closeProtocol: async () => ({
            ready: async () => {},
            resolve: async (id, approved) => approvals.push([id, approved]),
        }),
        customTitlebar: () => true,
        onClose: closes.on,
        window: {
            minimize: quit,
            toggleMaximize: quit,
            close: quit,
            isMaximized: async () => false,
            onMaximized: maximized.on,
        },
    };
}

test("bootstrap detects Android metadata and falls back to the callable Android bridge", () => {
    assert.equal(detectPlatform(true, undefined), "android");
    assert.equal(
        detectPlatform(false, () => {}),
        "android"
    );
    assert.equal(detectPlatform(false, { invoke: true }), "desktop");
    assert.equal(detectPlatform(false, undefined), "desktop");
});

test("Desktop capabilities, disposal and preference isolation are host-scoped", async () => {
    const desktop = createDesktopAdapter(environment(), desktopHost());
    const other = createDesktopAdapter(environment(), desktopHost());
    assert.equal(desktop.kind, "desktop");
    assert.equal(desktop.diagnostics, null);
    assert.equal(desktop.navigation.nativeBack, null);

    desktop.preferences.setItem("milo.test", "desktop");
    assert.equal(other.preferences.getItem("milo.test"), null);
    desktop.dispose();
    desktop.dispose();
    await assert.rejects(desktop.lifecycle.requestQuit(), { name: "AbortError" });
    other.dispose();
});

test("Android capabilities and diagnostics are host-scoped", async () => {
    const android = createAndroidAdapter(environment(), androidHost());
    assert.equal(android.kind, "android");
    assert.equal(android.window, null);
    assert.equal(android.lifecycle, null);
    assert.equal(android.navigation.nativeBack, null);
    assert.equal((await android.diagnostics.probe(request())).arch, "arm64");
    android.dispose();
});

test("system theme follows the host, explicit modes override it and updates stop at disposal", () => {
    const env = environment();
    const adapter = createDesktopAdapter(env, desktopHost());
    const colors = [];
    const off = adapter.theme.subscribe((color) => colors.push(color));
    assert.equal(get(adapter.theme), "light");
    env.systemTheme.matches = true;
    env.systemTheme.dispatchEvent(new Event("change"));
    adapter.theme.setMode("light");
    env.systemTheme.dispatchEvent(new Event("change"));
    adapter.theme.setMode("dark");
    env.systemTheme.matches = false;
    env.systemTheme.dispatchEvent(new Event("change"));
    adapter.theme.setMode("system");
    adapter.dispose();
    adapter.theme.setMode("dark");
    env.systemTheme.matches = true;
    env.systemTheme.dispatchEvent(new Event("change"));
    off();
    assert.deepEqual(colors, ["light", "dark", "light", "dark", "light"]);
    assert.equal(env.applied.at(-1), "light");
});

test("Desktop workspace falls back when storage fails and retries the same v3 snapshot", () => {
    const env = environment();
    const openStorage = env.storage;
    let denied = true;
    env.storage = () => {
        if (denied) throw new DOMException("Profile is unavailable", "SecurityError");
        return openStorage();
    };
    const platform = createDesktopAdapter(env, desktopHost());
    const welcome = "test.shell.welcome";
    const runtime = createWorkbenchRuntime({
        ...runtimeOptions,
        registerEditors: (registry) =>
            registry.register(
                "test.shell",
                "editor",
                { id: welcome, title: "Welcome", kind: "singleton", restore: true },
                { load: async () => ({ default: () => {} }) }
            ),
        loadWorkspace: (registry) => loadWorkbench(registry, { editorTypeId: welcome }, platform.preferences),
    });
    runtime.lifetime.add(platform.dispose);
    assert.equal(runtime.manager.focusedGroup.tabs[0].editorTypeId, welcome);
    const persistence = workspacePersistence(runtime.registry, platform.preferences);
    persistence.flush(runtime.manager.state);
    denied = false;
    persistence.flush(runtime.manager.state);
    const saved = JSON.parse(platform.preferences.getItem(workbenchStorageKey));
    assert.equal(saved.version, 3);
    assert.equal(saved.editor.groups[0].tabs[0].editorTypeId, welcome);
    assert.equal(
        loadWorkbench(runtime.registry, { editorTypeId: welcome }, platform.preferences).groups[0].tabs[0].id,
        runtime.manager.focusedGroup.tabs[0].id
    );
    return runtime.lifetime.dispose();
});

test("Desktop readiness and window subscriptions clean up with the Workbench lifetime", async () => {
    const host = desktopHost();
    const pending = Promise.withResolvers();
    host.window.isMaximized = () => pending.promise;
    const platform = createDesktopAdapter(environment(), host);
    const runtime = createWorkbenchRuntime(runtimeOptions);
    runtime.lifetime.add(platform.dispose);
    const ready = [];
    const maximized = [];
    platform.lifecycle.connect(
        (value) => ready.push(value),
        async () => false
    );
    await delay();
    assert.deepEqual(ready, [true]);
    assert.equal(host.closes.size, 1);
    host.closes.emit(1);
    await delay();
    assert.deepEqual(host.approvals, [[1, false]]);

    platform.window.observeMaximized((value) => maximized.push(value));
    host.maximized.emit(true);
    pending.resolve(false);
    await delay();
    assert.deepEqual(maximized, [true]);
    await runtime.lifetime.dispose();
    assert.equal(host.closes.size, 0);
    assert.equal(host.maximized.size, 0);
});

test("Desktop close defers approval to the guard and abandons stale approvals after disposal", async () => {
    const host = desktopHost();
    const adapter = createDesktopAdapter(environment(), host);
    const pending = Promise.withResolvers();
    let requested = 0;
    adapter.lifecycle.connect(
        () => {},
        async (approve) => {
            if (++requested === 2) await pending.promise;
            await approve();
            return true;
        }
    );
    await delay();
    host.closes.emit(1);
    await delay();
    assert.deepEqual(host.approvals, [[1, true]]);
    host.closes.emit(2);
    host.closes.emit(2);
    assert.equal(requested, 2);
    adapter.dispose();
    pending.resolve();
    await delay();
    assert.deepEqual(host.approvals, [[1, true]]);
});

test("Android validates diagnostic responses and bounds a stuck probe", async () => {
    const host = androidHost();
    const adapter = createAndroidAdapter(environment(), host, 15);
    assert.equal((await adapter.diagnostics.probe(request())).storageOK, true);
    host.probe = async () => ({ ...info, storageOK: "yes" });
    await assert.rejects(adapter.diagnostics.probe(request()), /Unexpected native runtime response/);
    let nativeSignal;
    host.probe = (signal) => {
        nativeSignal = signal;
        return new Promise(() => {});
    };
    await assert.rejects(adapter.diagnostics.probe(request()), { name: "TimeoutError" });
    assert.equal(nativeSignal.aborted, true);
    adapter.dispose();
});

test("Android matches events emitted during the Go call and cleans each subscription", async () => {
    const host = androidHost();
    let nonce;
    host.emitProbe = async (value) => {
        nonce = value;
        host.events.emit(value + "-stale");
    };
    const adapter = createAndroidAdapter(environment(), host);
    let completed = false;
    const event = adapter.diagnostics.testEvent(request()).then(() => {
        completed = true;
    });
    await delay();
    assert.equal(completed, false);
    assert.equal(host.events.size, 1);
    host.events.emit(nonce);
    await event;
    assert.equal(host.events.size, 0);

    host.emitProbe = async (value) => host.events.emit(value);
    await adapter.diagnostics.testEvent(request());
    assert.equal(host.events.size, 0);
    host.emitProbe = async () => {
        throw new Error("Binding error");
    };
    await assert.rejects(adapter.diagnostics.testEvent(request()), /Binding error/);
    assert.equal(host.events.size, 0);
    adapter.dispose();
});

test("Android action cancellation, timeout and terminal disposal release event subscriptions", async () => {
    const host = androidHost();
    const adapter = createAndroidAdapter(environment(), host, 20);
    const runtime = createWorkbenchRuntime(runtimeOptions);
    runtime.lifetime.add(adapter.dispose);
    runtime.contributions.register(
        "test.shell",
        "action",
        { id: "test.shell.probe", title: "Probe" },
        {
            run: (_args, signal) => adapter.diagnostics.testEvent(signal),
        }
    );
    const controller = new AbortController();
    const running = runtime.actions.invoke({ id: "test.shell.probe" }, "test.shell", { signal: controller.signal });
    assert.equal(host.events.size, 1);
    controller.abort();
    assert.equal(await running, false);
    assert.equal(host.events.size, 0);
    await assert.rejects(adapter.diagnostics.testEvent(request()), { name: "TimeoutError" });
    assert.equal(host.events.size, 0);
    const event = adapter.diagnostics.testEvent(request());
    const cancelled = assert.rejects(event, { name: "AbortError" });
    await runtime.lifetime.dispose();
    await cancelled;
    assert.equal(host.events.size, 0);
});
