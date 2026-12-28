import assert from "node:assert/strict";
import test from "node:test";
import { createDocumentLoader } from "../src/lib/modules/plugins/document-loader.ts";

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
