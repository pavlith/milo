import assert from "node:assert/strict";
import test from "node:test";
import { createDocumentLoader, scheduleDocumentPreload } from "../src/lib/modules/plugins/document-loader.ts";

test("document loader shares concurrent and completed reads within an activation", async () => {
    let calls = 0;
    const load = createDocumentLoader(async () => { calls++; return "<main>plugin</main>"; });
    const first = load();
    assert.equal(load(), first);
    assert.equal(await first, "<main>plugin</main>");
    assert.equal(await load(), "<main>plugin</main>");
    assert.equal(calls, 1);
});

test("failed reads can retry and separate activations do not share documents", async () => {
    let calls = 0;
    const source = async () => { if (++calls === 1) throw new Error("failed"); return String(calls); };
    const load = createDocumentLoader(source);
    await assert.rejects(load(), /failed/);
    assert.equal(await load(), "2");
    assert.equal(await createDocumentLoader(source)(), "3");
});

test("cancelled preload does not fetch a document", async () => {
    let calls = 0;
    const controller = new AbortController();
    scheduleDocumentPreload(async () => { calls++; return ""; }, controller.signal, 0);
    controller.abort();
    await new Promise(resolve => setTimeout(resolve, 10));
    assert.equal(calls, 0);
});

test("preload warms the existing activation cache", async () => {
    let calls = 0;
    let complete;
    const done = new Promise(resolve => { complete = resolve; });
    const load = createDocumentLoader(async () => { calls++; complete(); return "html"; });
    scheduleDocumentPreload(load, new AbortController().signal, 0);
    await done;
    assert.equal(await load(), "html");
    assert.equal(calls, 1);
});
