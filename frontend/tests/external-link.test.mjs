import assert from "node:assert/strict";
import test from "node:test";
import { createExternalLinkGate } from "../src/lib/platform/desktop/external-link.ts";

test("browser launch requires confirmation and a fresh grant", async () => {
    const launched = [];
    let approved = false, authorized = true;
    const gate = createExternalLinkGate(async () => approved, async url => { launched.push(url); });
    const run = () => gate("https://example.com", "example.plugin", "en", new AbortController().signal, async () => authorized);
    assert.equal(await run(), false);
    approved = true; authorized = false;
    assert.equal(await run(), false);
    authorized = true;
    assert.equal(await run(), true);
    assert.deepEqual(launched, ["https://example.com"]);
});
test("only one dialog can be active and an aborted frame cannot launch", async () => {
    let decide, launched = false;
    const gate = createExternalLinkGate(() => new Promise(resolve => { decide = resolve; }), async () => { launched = true; });
    const request = new AbortController();
    const run = () => gate("https://example.com", "example.plugin", "en", request.signal, async () => true);
    const pending = run();
    assert.equal(await run(), false);
    request.abort(); decide(true);
    assert.equal(await pending, false);
    assert.equal(launched, false);
});
