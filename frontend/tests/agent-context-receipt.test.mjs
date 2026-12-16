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


test("content receipts require explicit approval, exact revisions and bounded excerpts", () => {
    const excerpt = { version: 1, ref, revision: "r1", supported: true, text: "Evidence", partial: false };
    const approved = { ...request, resourceContext: { ...request.resourceContext, content: true } };
    const contentRaw = (contents) => {
        const json = JSON.stringify({ graph, contents, truncated: false, incomplete: false });
        const bytes = new TextEncoder().encode(json).length;
        return raw({ callId: "c", json, bytes, estimatedTokens: Math.ceil(bytes / 3) + 32 });
    };
    const good = contentRaw([excerpt]);
    assert.throws(() => decodeCompletion(good, request));
    assert.throws(() => decodeCompletion(raw(), approved));
    const { receipt } = decodeCompletion(good, approved);
    assert.deepEqual(receipt.content.excerpts, [excerpt]);
    for (const bad of [[{ ...excerpt, revision: "wrong" }], [{ ...excerpt, ref: { ...ref, id: "secret" } }],
        [excerpt, excerpt], [{ ...excerpt, text: "x".repeat(1025) }], [{ ...excerpt, text: "\u0000" }],
        [{ ...excerpt, text: "\ud800" }]]) assert.throws(() => decodeCompletion(contentRaw(bad), approved));
    const messages = [{ role: "user", content: "Q" }, reply];
    const citation = "[[content:" + address + "]]";
    assert.equal(citationParts(citation, turnSources(messages, { 1: receipt }, 1))[0].source.excerpt.text, "Evidence");
    const metadata = decodeCompletion(raw(), request).receipt;
    assert.equal(citationParts(citation, turnSources(messages, { 1: metadata }, 1))[0].source, undefined);
});
