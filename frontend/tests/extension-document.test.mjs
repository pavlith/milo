import assert from "node:assert/strict";
import test from "node:test";
import { createDocumentLoader } from "../src/lib/modules/extensions/document-loader.ts";

test("concurrent extension surfaces share a successful document request", async () => {
    let calls = 0;
    const load = createDocumentLoader(async () => { calls++; return "<main>Mail</main>"; });
    const first = load();
    assert.equal(load(), first);
    assert.equal(await first, "<main>Mail</main>");
    assert.equal(await load(), "<main>Mail</main>");
    assert.equal(calls, 1);
});

test("a rejected document request does not poison subsequent mounts", async () => {
    let calls = 0;
    const load = createDocumentLoader(async () => {
        if (++calls === 1) throw new Error("extension frontend unavailable");
        return "ready";
    });
    const first = load();
    assert.equal(load(), first);
    await assert.rejects(first, /frontend unavailable/);
    assert.equal(await load(), "ready");
    assert.equal(calls, 2);
});

test("document caches are independent across activation sessions", async () => {
    const first = createDocumentLoader(async () => "old");
    const second = createDocumentLoader(async () => "new");
    assert.equal(await first(), "old");
    assert.equal(await second(), "new");
});
