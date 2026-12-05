import assert from "node:assert/strict";
import { once } from "node:events";
import test from "node:test";
import { BridgeError, connect } from "@milo-platform/extension-ui";
import { actionJSON, ownedClient } from "@milo-platform/extension-ui/workspace";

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
