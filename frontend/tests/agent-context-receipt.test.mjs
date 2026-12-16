import assert from "node:assert/strict";
import test from "node:test";
import { decodeCompletion, citationParts, turnSources } from "../src/lib/modules/agent/context-receipt.ts";

const ref = { owner: "example.notes", type: "block", id: "a" };
const address = "milo://example.notes/block/a";
const graph = { version: 1, seed: ref, nodes: [{ resource: { ref, title: "A", revision: "r1" }, depth: 0 }],
    edges: [], truncated: false, incomplete: true, incomingIndexed: true };
const json = JSON.stringify(graph), bytes = new TextEncoder().encode(json).length;
const reply = { role: "assistant", content: "See [[source:" + address + "]]" };
const context = { callId: "c", json, bytes, estimatedTokens: Math.ceil(bytes / 3) + 32 };
const request = { mode: "ask", provider: "api", messages: [], resourceContext: { callId: "c", handle: "r1", scope: [{ handle: "r1", address }] } };
const raw = (value = context) => JSON.stringify({ reply, context: value });

test("native receipt is validated against exact approval and budget and separated from model history", () => {
    const decoded = decodeCompletion(raw(), request);
    assert.deepEqual(decoded.reply, reply);
    assert.deepEqual(decoded.receipt.graph, graph);
    assert.equal(decoded.receipt.bytes, bytes);
    for (const patch of [{ callId: "other" }, { bytes: bytes + 1 }, { estimatedTokens: 1 },
        { json: "{}" }, { extra: true }]) assert.throws(() => decodeCompletion(raw({ ...context, ...patch }), request));
    assert.throws(() => decodeCompletion(raw(), { ...request, resourceContext: { ...request.resourceContext, scope: [] } }));
    assert.throws(() => decodeCompletion(JSON.stringify(reply), request));
    assert.deepEqual(decodeCompletion(JSON.stringify(reply), { ...request, resourceContext: undefined }), { reply });
});

test("only same-turn delivered canonical references become clickable citations", () => {
    const { receipt } = decodeCompletion(raw(), request);
    const messages = [{ role: "user", content: "Q" }, reply, { role: "user", content: "Another" }, reply];
    const sources = turnSources(messages, { 1: receipt }, 1);
    const text = "A [[source:" + address + "]] B [[source:milo://example.notes/block/secret]]";
    assert.deepEqual(citationParts(text, sources).map(p => [p.text, p.source?.address]), [
        ["A ", undefined], ["[1]", address], [" B [[source:milo://example.notes/block/secret]]", undefined]
    ]);
    assert.deepEqual(turnSources(messages, { 1: receipt }, 3), []);
    assert.deepEqual(citationParts(reply.content, []), [{ text: reply.content }]);
});
