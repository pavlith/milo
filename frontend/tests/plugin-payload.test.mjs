import assert from "node:assert/strict";
import { once } from "node:events";
import test from "node:test";
import { BridgeError, connect } from "@milo-platform/plugin-ui";
import { actionJSON, ownedClient } from "@milo-platform/plugin-ui/workspace";

test("action payloads preserve Unicode and respect the wire field and count limits", () => {
    const input = {
        text: "ASCII".repeat(75) + "é".repeat(57) + "русская строка".repeat(35) + "界🦊".repeat(230) + "\ud800",
    };
    for (const prefix of ["p", "part"]) {
        const parts = actionJSON(input, prefix);
        const values = Object.values(parts);
        assert.equal(JSON.stringify(input), values.join(""));
        assert.deepEqual(Object.keys(parts), values.map((_, i) => prefix + i));
        assert.ok(values.every(value => Buffer.byteLength(value) <= 512));
        assert.ok(values.every(value => !value.endsWith("\ud83e")));
    }
    assert.throws(() => actionJSON({ text: "🦊".repeat(2500) }), RangeError);
});

test("owned clients scope operations and share the unavailable error code", async () => {
    const request = new AbortController();
    const client = ownedClient("example.owner", {
        async query(id, input, signal) {
            assert.equal(id, "example.owner.list");
            assert.deepEqual(input, {});
            assert.equal(signal, request.signal);
            return [];
        },
        async invoke(reference) {
            assert.deepEqual(reference, { id: "example.owner.open", args: { resource: "inbox" } });
            return false;
        },
    });
    assert.deepEqual(await client.query("list", {}, request.signal), []);
    await assert.rejects(() => client.open("open", "inbox"), error => error instanceof BridgeError && error.code === -32003);
});

test("cancelling an isolated query releases its pending request and notifies the host", async (t) => {
    let remote;
    globalThis.document = { querySelector: () => ({ content: "nonce" }) };
    globalThis.window = {
        parent: {
            postMessage(request, origin, [port]) {
                assert.equal(request.nonce, "nonce");
                assert.equal(origin, "*");
                remote = port;
                port.postMessage({
                    type: "milo.connected", version: "1",
                    surface: { kind: "view", id: "example.owner.view", theme: "light", locale: "en" },
                });
            },
        },
    };
    t.after(() => {
        remote?.close();
        delete globalThis.window;
        delete globalThis.document;
    });
    const bridge = await connect();
    t.after(bridge.close);
    let legacyAppearance;
    const stop = bridge.onAppearance(value => { legacyAppearance = value; });
    stop();
    assert.deepEqual(legacyAppearance, { theme: "light", locale: "en", colors: {} });
    const controller = new AbortController();
    const before = once(remote, "message");
    const result = bridge.query("example.owner.list", {}, controller.signal);
    const [request] = await before;
    assert.equal(request.method, "data.query");

    const cancellation = once(remote, "message");
    controller.abort();
    await assert.rejects(result, { name: "AbortError" });
    assert.deepEqual(await cancellation, [{ type: "milo.request.cancel", id: request.id }]);
    remote.postMessage({ id: request.id, result: "late" });

    const next = once(remote, "message");
    const nextResult = bridge.query("example.owner.list", {});
    const [replacement] = await next;
    remote.postMessage({ id: replacement.id, result: ["ready"] });
    assert.deepEqual(await nextResult, ["ready"]);

    const integration = once(remote, "message");
    const opened = bridge.integrations.open({ id: "example.lookup", version: 1 }, "open", { resource: "one" });
    const [requestToHost] = await integration;
    assert.equal(requestToHost.method, "integration.call");
    assert.deepEqual(requestToHost.params, { id: "example.lookup", version: 1, operation: "open", input: { resource: "one" } });
    remote.postMessage({ id: requestToHost.id, result: { value: null, opened: true } });
    assert.equal(await opened, true);
});

test("isolated surfaces receive supported density and allowlisted colors only", async (t) => {
    let remote;
    globalThis.CSS = { supports: (property, value) => property === "color" && /^(?:#161616|#f4f4f4|var\(--ring\))$/.test(value) };
    globalThis.document = { querySelector: () => ({ content: "nonce" }) };
    globalThis.window = {
        parent: {
            postMessage(_request, _origin, [port]) {
                remote = port;
                port.postMessage({
                    type: "milo.connected", version: "1",
                    surface: { kind: "view", id: "example.owner.view", theme: "light", locale: "en" },
                    appearance: { theme: "dark", locale: "ru", density: "touch", colors: {
                        background: " #161616 ", "popover-foreground": "#f4f4f4",
                        foreground: "var(--ring)", position: "#161616",
                    } },
                });
            },
        },
    };
    t.after(() => {
        remote?.close();
        delete globalThis.window;
        delete globalThis.document;
        delete globalThis.CSS;
    });
    const bridge = await connect();
    t.after(bridge.close);
    const updates = [];
    const updated = new Promise(resolve => {
        bridge.onAppearance(appearance => {
            updates.push(appearance);
            if (updates.length === 2) resolve();
        });
    });
    remote.postMessage({
        type: "milo.appearance",
        appearance: { theme: "light", locale: "en", density: "48px", colors: { background: "url(example)" } },
    });
    await updated;
    assert.deepEqual(updates, [
        { theme: "dark", locale: "ru", density: "touch", colors: { background: "#161616", "popover-foreground": "#f4f4f4" } },
        { theme: "light", locale: "en", colors: {} },
    ]);
});

test("isolated surface state is restored on connect and writes stay bounded", async (t) => {
    let remote;
    globalThis.document = { querySelector: () => ({ content: "nonce" }) };
    globalThis.window = {
        parent: {
            postMessage(_request, _origin, [port]) {
                remote = port;
                port.postMessage({
                    type: "milo.connected", version: "1",
                    surface: { kind: "editor", id: "example.owner.editor", theme: "light", locale: "en" },
                    surfaceState: '{"scroll":240}',
                });
            },
        },
    };
    t.after(() => {
        remote?.close();
        delete globalThis.window;
        delete globalThis.document;
    });
    const bridge = await connect();
    t.after(bridge.close);
    assert.equal(bridge.surfaceState, '{"scroll":240}');
    const state = once(remote, "message");
    bridge.setSurfaceState("x".repeat(2049));
    bridge.setSurfaceState('{"scroll":360}');
    assert.deepEqual(await state, [{ type: "milo.surface.state", value: '{"scroll":360}' }]);

    const refresh = once(remote, "message");
    bridge.refreshView("example.owner.sidebar");
    assert.deepEqual(await refresh, [{ type: "milo.view.refresh", id: "example.owner.sidebar" }]);
});

async function hiddenView(t) {
    let remote;
    globalThis.document = { querySelector: () => ({ content: "nonce" }) };
    globalThis.window = {
        parent: {
            postMessage(_request, _origin, [port]) {
                remote = port;
                port.postMessage({
                    type: "milo.connected", version: "1", visible: false,
                    surface: { kind: "view", id: "example.owner.view", theme: "dark", locale: "en" },
                });
            },
        },
    };
    const bridge = await connect();
    t.after(() => {
        bridge.close();
        remote.close();
        delete globalThis.window;
        delete globalThis.document;
    });
    return { bridge, remote };
}

test("a hidden view coalesces refresh and data invalidations and stops polling", async t => {
    const { bridge, remote } = await hiddenView(t);
    let refreshes = 0;
    let polls = 0;
    const reload = () => { refreshes++; };
    bridge.onVisibleDataChanged(reload);
    const registered = once(remote, "message");
    bridge.onRefresh(reload);
    await registered;
    bridge.pollWhileVisible(60_000, () => { polls++; });
    const ready = once(remote, "message");
    bridge.markReady();
    bridge.markReady();
    assert.equal((await ready)[0].type, "milo.surface.ready");
    const completion = once(remote, "message");
    for (let i = 0; i < 10; i++) remote.postMessage({ type: "milo.data.changed" });
    remote.postMessage({ type: "milo.refresh", id: 1 });
    assert.deepEqual((await completion)[0], { type: "milo.refresh.done", id: 1 });
    assert.equal(refreshes, 0);
    assert.equal(polls, 0);
    const visible = new Promise(resolve => bridge.onVisibilityChange(show => { if (show) resolve(); }));
    remote.postMessage({ type: "milo.surface.visibility", visible: true });
    await visible;
    await Promise.resolve();
    assert.equal(refreshes, 1);
    assert.equal(polls, 1);
});

test("eviction flush precedes approval and a hold or RPC revokes the reservation", async t => {
    const { bridge, remote } = await hiddenView(t);
    const messages = [];
    remote.on("message", data => messages.push(data));
    const prepare = async id => {
        const result = new Promise(resolve => {
            const receive = message => {
                if (message.type !== "milo.surface.eviction-result" || message.id !== id) return;
                remote.off("message", receive);
                resolve(message.allowed);
            };
            remote.on("message", receive);
        });
        remote.postMessage({ type: "milo.surface.prepare-eviction", id });
        return result;
    };
    bridge.onPrepareEviction(() => {
        bridge.setSurfaceState('{"selected":"group:1"}');
        return true;
    });
    bridge.setEvictionAllowed(true);
    assert.equal(await prepare(1), true);
    assert.equal(messages.at(-2).type, "milo.surface.state");
    const release = bridge.holdEviction();
    assert.equal(await prepare(2), false);
    assert.ok(messages.some(message => message.type === "milo.surface.eviction-released" && message.id === 1));
    release();
    assert.equal(await prepare(3), true);
    remote.postMessage({ type: "milo.surface.cancel-eviction", id: 1 });
    const query = bridge.query("example.owner.list", {});
    const [revoked] = await once(remote, "message");
    assert.deepEqual(revoked, { type: "milo.surface.eviction-released", id: 3 });
    const [request] = await once(remote, "message");
    remote.postMessage({ id: request.id, result: [] });
    assert.deepEqual(await query, []);
    remote.postMessage({ type: "milo.surface.visibility", visible: true });
    assert.equal(await prepare(4), false);
});

test("expired and cancelled preparations release only their own reservation", async t => {
    const { bridge, remote } = await hiddenView(t);
    const permission = once(remote, "message");
    bridge.setEvictionAllowed(true);
    bridge.onPrepareEviction(() => true);
    await permission;
    t.mock.timers.enable({ apis: ["setTimeout"] });
    const exchange = async (type, id) => {
        const response = once(remote, "message");
        remote.postMessage({ type: "milo.surface." + type, id });
        return (await response)[0];
    };
    assert.equal((await exchange("prepare-eviction", 1)).allowed, true);
    const expired = once(remote, "message");
    t.mock.timers.tick(2500);
    assert.deepEqual((await expired)[0], { type: "milo.surface.eviction-released", id: 1 });
    assert.equal((await exchange("prepare-eviction", 2)).allowed, true);
    remote.postMessage({ type: "milo.surface.cancel-eviction", id: 1 });
    assert.equal((await exchange("prepare-eviction", 3)).allowed, false);
    assert.equal((await exchange("cancel-eviction", 2)).id, 2);
    assert.equal((await exchange("prepare-eviction", 4)).allowed, true);
});

test("the integration client sends the same versioned contract and returns only projected results", async () => {
    const { pluginIntegrations } = await import("@milo-platform/plugin-ui/integrations");
    const abort = new AbortController();
    const capability = { id: "example.lookup", version: 1 };
    const calls = [];
    const integrations = pluginIntegrations(async (method, params, signal) => {
        calls.push([method, params, signal]);
        if (method === "integration.available") return true;
        return params.operation === "open" ? { value: null, opened: true } : { value: ["found"] };
    });
    assert.equal(await integrations.available(capability, "find", abort.signal), true);
    assert.deepEqual(await integrations.call(capability, "find", { text: "name" }, abort.signal), ["found"]);
    assert.equal(await integrations.open(capability, "open", { resource: "one" }, abort.signal), true);
    assert.deepEqual(calls, [
        ["integration.available", { ...capability, operation: "find" }, abort.signal],
        ["integration.call", { ...capability, operation: "find", input: { text: "name" } }, abort.signal],
        ["integration.call", { ...capability, operation: "open", input: { resource: "one" } }, abort.signal],
    ]);
});

test("trusted integration routing rejects stale sessions and passes only dispatch status to the plugin", async () => {
    const { resolveIntegration } = await import("../src/lib/modules/plugins/integrations.ts");
    const signal = new AbortController().signal;
    const target = "example.owner";
    const action = { id: target + ".open", args: { resource: "one" } };
    const reply = { value: null, route: { target, session: "lease-1", action } };
    let session = "lease-2";
    const server = {
        Active(owner) {
            assert.equal(owner, target);
            return { cancelOn: async () => ({ session, manifest: { id: owner } }) };
        },
    };
    const calls = [];
    const invoke = async (...args) => { calls.push(args); return true; };
    assert.deepEqual(await resolveIntegration(server, reply, signal, invoke), { value: null, opened: false });
    session = "lease-1";
    assert.deepEqual(await resolveIntegration(server, reply, signal, invoke), { value: null, opened: true });
    assert.deepEqual(await resolveIntegration(server, { value: { route: reply.route } }, signal, invoke), { value: { route: reply.route } });
    assert.deepEqual(calls, [[action, target]]);
});

test("column storage uses the plugin snapshot and sends only per-table changes", async t => {
    const state = { version: 1, order: ["phone", "name"], hidden: ["phone"] };
    let remote;
    globalThis.document = { querySelector: () => ({ content: "nonce" }) };
    globalThis.window = {
        parent: {
            postMessage(request, origin, [port]) {
                remote = port;
                port.postMessage({
                    type: "milo.connected", version: "1",
                    surface: { kind: "editor", id: "example.owner.editor", theme: "light", locale: "en" },
                    tableColumns: new Map([["people", state]]),
                });
            },
        },
    };
    t.after(() => {
        remote?.close();
        delete globalThis.window;
        delete globalThis.document;
    });
    const bridge = await connect();
    t.after(bridge.close);
    const { columnStorage } = bridge;
    assert.deepEqual(columnStorage.read("people"), state);
    assert.equal(columnStorage.read("companies"), undefined);
    for (const value of [{ ...state, hidden: [] }, null]) {
        const sent = once(remote, "message");
        columnStorage.write("people", value);
        assert.deepEqual(await sent, [{ type: "milo.table.columns", tableId: "people", value }]);
        assert.deepEqual(columnStorage.read("people"), value ?? undefined);
    }
});

test("settings report only close state and navigate sections over the original isolated port", async t => {
    let remote;
    globalThis.document = { querySelector: () => ({ content: "nonce" }) };
    globalThis.window = {
        addEventListener() {}, removeEventListener() {},
        parent: { postMessage(_, origin, [port]) {
            remote = port;
            port.postMessage({ type: "milo.connected", version: "1",
                surface: { kind: "settings", id: "example.settings", theme: "light", locale: "en" } });
        } },
    };
    const bridge = await connect();
    t.after(() => {
        bridge.close();
        remote.close();
        delete globalThis.window;
        delete globalThis.document;
    });
    const status = once(remote, "message");
    bridge.setDialogStatus(true, false);
    assert.deepEqual(await status, [{ type: "milo.dialog.status", dirty: true, saving: false }]);
    const refreshed = new Promise(resolve => bridge.onRefresh(resolve));
    remote.postMessage({ type: "milo.settings.section", section: "smtp" });
    await refreshed;
    assert.equal(bridge.surface.section, "smtp");
});
