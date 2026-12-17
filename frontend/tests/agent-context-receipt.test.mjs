import assert from "node:assert/strict";
import test from "node:test";
import { readFileSync } from "node:fs";
import { validResourceContent, validResourceContentRequest } from "@milo-platform/plugin-ui/resource";
import { decodeCompletion, citationParts, turnSources, receiptSourceGroups, fragmentNavigationAddress } from "../src/lib/modules/agent/context-receipt.ts";

const ref = { owner: "example.notes", type: "block", id: "a" };
const address = "milo://example.notes/block/a";
const graph = { version: 1, seed: ref, nodes: [{ resource: { ref, title: "A", revision: "r1" }, depth: 0 }],
    edges: [], truncated: false, incomplete: true, incomingIndexed: false };
const json = JSON.stringify(graph), bytes = new TextEncoder().encode(json).length;
const reply = { role: "assistant", content: "See [[source:" + address + "]]" };
const context = { callId: "c", json, bytes, estimatedTokens: Math.ceil(bytes / 3) + 32 };
const request = { mode: "ask", provider: "api", messages: [], resourceContext: { callId: "c", handle: "r1", relations: false, approvalId: "9f1f9096-fb8f-4650-ae26-b64cd1625ec9",
    approvedAt: 123, recipient: { provider: "api" }, scope: [{ handle: "r1", address }] } };
const raw = (value = context) => {
    let count = 0;
    try {
        const contents = JSON.parse(value.json).contents ?? [];
        count = new Set(contents.map(item => JSON.stringify(item.ref))).size;
    } catch {}
    return JSON.stringify({ reply, context: { budget: { providerCalls: Math.max(2, count), contentReads: count, elapsedMillis: 0 }, ...value } });
};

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
    assert.deepEqual(citationParts(text, sources).map(p => [p.text, p.target?.source.address]), [
        ["A ", undefined], ["[1]", address], [" B [[source:milo://example.notes/block/secret]]", undefined]
    ]);
    assert.deepEqual(turnSources(messages, { 1: receipt }, 3), []);
    assert.deepEqual(citationParts(reply.content, []), [{ text: reply.content }]);
});


test("content receipts require explicit approval, exact revisions and bounded excerpts", () => {
    const excerpt = { version: 1, ref, revision: "r1", supported: true, fragmentId: "body", kind: "text", text: "Evidence", partial: false };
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
    assert.deepEqual(receipt.content.fragments, [excerpt]);
    for (const bad of [[{ ...excerpt, revision: "wrong" }], [{ ...excerpt, ref: { ...ref, id: "secret" } }],
        [excerpt, excerpt], [{ ...excerpt, text: "x".repeat(1025) }], [{ ...excerpt, text: "\u0000" }],
        [{ ...excerpt, text: "\ud800" }], [{ ...excerpt, text: "界".repeat(342) }], [{ ...excerpt, fragmentId: "forged#id" }], [{ ...excerpt, kind: "binary" }]]) assert.throws(() => decodeCompletion(contentRaw(bad), approved));
    const messages = [{ role: "user", content: "Q" }, reply];
    const citation = "[[fragment:" + address + "#body]]";
    assert.equal(citationParts(citation, turnSources(messages, { 1: receipt }, 1))[0].target.fragment.excerpt.text, "Evidence");
    const forged = "[[fragment:" + address + "#other]]";
    assert.deepEqual(citationParts(forged, turnSources(messages, { 1: receipt }, 1)), [{ text: forged }]);
    const metadata = decodeCompletion(raw(), request).receipt;
    assert.equal(citationParts(citation, turnSources(messages, { 1: metadata }, 1))[0].target, undefined);
});

test("relation receipts require an independent opt-in", () => {
    const target = { owner: "example.tasks", type: "task", id: "b" };
    const scope = [...request.resourceContext.scope, { handle: "r2", address: "milo://example.tasks/task/b" }];
    const json = JSON.stringify({ ...graph, incomingIndexed: true,
        nodes: [...graph.nodes, { resource: { ref: target, title: "B", revision: "r2" }, depth: 1 }],
        edges: [{ source: ref, target, kind: "references" }] });
    const bytes = new TextEncoder().encode(json).length;
    const value = raw({ callId: "c", json, bytes, estimatedTokens: Math.ceil(bytes / 3) + 32 });
    assert.throws(() => decodeCompletion(value, { ...request, resourceContext: { ...request.resourceContext, scope } }));
    const { receipt } = decodeCompletion(value, { ...request, resourceContext: { ...request.resourceContext, scope, relations: true } });
    assert.equal(receipt.graph.edges.length, 1);
});

test("TypeScript and Go resource content contracts share wire fixtures", () => {
    const { request, available, unavailable, multiple } = JSON.parse(readFileSync(
        new URL("../../sdk/go/protocol/testdata/resource-content-wire.json", import.meta.url), "utf8"));
    assert.equal(validResourceContentRequest(request), true);
    assert.equal(validResourceContent(available, request), true);
    assert.equal(validResourceContent(unavailable, request), true);
    assert.equal(validResourceContent({ ...available, fragments: [{ ...available.fragments[0], text: "界界" }] }, request), false);
    assert.equal(validResourceContent({ ...available, revision: "r2" }, request), false);
    assert.equal(validResourceContent({ ...unavailable, kind: "text" }, request), false);
    assert.equal(validResourceContentRequest(multiple.request), true);
    assert.equal(validResourceContent(multiple.valid, multiple.request), true);
    for (const [index, invalid] of multiple.invalid.entries()) {
        assert.equal(validResourceContent(invalid, multiple.request), false, "invalid multi-fragment wire fixture " + index);
    }
});

test("computed fragments must bind exactly to approved outgoing source revisions", () => {
    const target = { ...ref, id: "dependency" };
    const scope = [...request.resourceContext.scope, { handle: "r2", address: "milo://example.notes/block/dependency" }];
    const approved = { ...request, resourceContext: { ...request.resourceContext, content: true, relations: true, scope } };
    const receiptGraph = { ...graph, incomingIndexed: true,
        nodes: [...graph.nodes, { resource: { ref: target, title: "B", revision: "r2" }, depth: 1 }],
        edges: [{ source: ref, target, kind: "references" }] };
    const excerpt = { version: 1, ref, revision: "r1", supported: true, fragmentId: "body", kind: "text",
        text: "Sum = 12", partial: false, dependencies: [{ ref: target, revision: "r2" }] };
    const envelope = (fragment, graph = receiptGraph) => {
        const json = JSON.stringify({ graph, contents: [fragment], truncated: false, incomplete: false });
        const bytes = new TextEncoder().encode(json).length;
        return raw({ callId: "c", json, bytes, estimatedTokens: Math.ceil(bytes / 3) + 32 });
    };
    assert.deepEqual(decodeCompletion(envelope(excerpt), approved).receipt.content.fragments, [excerpt]);
    for (const dependencies of [[{ ref: target, revision: "old" }], [{ ref, revision: "r1" }],
        [{ ref: { ...target, id: "foreign" }, revision: "r2" }], [...excerpt.dependencies, ...excerpt.dependencies]]) {
        assert.throws(() => decodeCompletion(envelope({ ...excerpt, dependencies }), approved));
    }
    const withoutRelations = { ...approved, resourceContext: { ...approved.resourceContext, relations: false } };
    assert.throws(() => decodeCompletion(envelope(excerpt, graph), withoutRelations));
});

test("distinct same-resource passages retain their exact citation and aggregate budget", () => {
    const a = { version: 1, ref, revision: "r1", supported: true, fragmentId: "first", kind: "text", text: "One", partial: false, position: 0 };
    const b = { ...a, fragmentId: "second", text: "Two", position: 1 };
    const approved = { ...request, resourceContext: { ...request.resourceContext, content: true } };
    const envelope = contents => {
        const json = JSON.stringify({ graph, contents, truncated: false, incomplete: false });
        const bytes = new TextEncoder().encode(json).length;
        return raw({ callId: "c", json, bytes, estimatedTokens: Math.ceil(bytes / 3) + 32 });
    };
    const { receipt } = decodeCompletion(envelope([a, b]), approved);
    const messages = [{ role: "user", content: "Q" }, reply];
    const sources = turnSources(messages, { 1: receipt }, 1);
    assert.equal(citationParts("[[fragment:" + address + "#second]]", sources)[0].target.fragment.excerpt.text, "Two");
    assert.throws(() => decodeCompletion(envelope([a, a]), approved));
    assert.throws(() => decodeCompletion(envelope([{ ...a, text: "x".repeat(600) }, { ...b, text: "x".repeat(600) }]), approved));
    assert.throws(() => decodeCompletion(envelope([{ ...a, additional: [b] }]), approved));
    const { version, ref: source, revision, supported, ...first } = a;
    const { version: _version, ref: _source, revision: _revision, supported: _supported, ...second } = b;
    assert.equal(validResourceContent({ version, ref: source, revision, supported, fragments: [first, second] },
        { version: 1, ref, revision: "r1", maxBytes: 16, maxFragments: 2 }), true);
});

test("fragment citations select the exact historical receipt and reject ambiguous reused markers", () => {
    const excerpt = { version: 1, ref, revision: "r1", supported: true, fragmentId: "body", kind: "text", text: "One", partial: false };
    const approved = { ...request, resourceContext: { ...request.resourceContext, content: true } };
    const receiptFor = (passages, revision = "r1") => {
        const g = { ...graph, nodes: [{ resource: { ref, title: "A", revision }, depth: 0 }] };
        const json = JSON.stringify({ graph: g, contents: passages, truncated: false, incomplete: false });
        const bytes = new TextEncoder().encode(json).length;
        return decodeCompletion(raw({ callId: "c", json, bytes, estimatedTokens: Math.ceil(bytes / 3) + 32 }), approved).receipt;
    };
    const first = receiptFor([excerpt]);
    const second = receiptFor([{ ...excerpt, fragmentId: "another", text: "Two" }]);
    const messages = [{ role: "user", content: "Q" }, reply, reply, reply, { role: "user", content: "Next" }, reply];
    const marker = "[[fragment:" + address + "#body]]";
    const source = citationParts(marker, turnSources(messages, { 1: first, 2: second }, 3))[0];
    assert.equal(source.target.fragment.receiptIndex, 1);
    assert.equal(source.target.fragment.excerpt.text, "One");
    assert.equal(citationParts(marker, turnSources(messages, { 1: first }, 5))[0].target, undefined);
    const laterMetadata = receiptFor([], "r2");
    const historical = citationParts(marker, turnSources(messages, { 1: first, 2: laterMetadata }, 3))[0].target.fragment;
    assert.equal(historical.excerpt.revision, "r1");
    assert.equal(historical.receiptIndex, 1);
    assert.deepEqual(citationParts(reply.content, turnSources(messages, { 1: first, 2: laterMetadata }, 3)),
        [{ text: reply.content }]);
    const changed = receiptFor([{ ...excerpt, text: "Changed window", partial: true }]);
    const revised = receiptFor([{ ...excerpt, revision: "r2", text: "New revision" }], "r2");
    for (const conflict of [changed, revised]) {
        assert.deepEqual(citationParts(marker, turnSources(messages, { 1: first, 2: conflict }, 3)), [{ text: marker }]);
    }
    assert.equal(citationParts(marker, turnSources(messages, { 1: first, 2: first }, 3))[0].target.fragment.receiptIndex, 2);
    assert.equal(citationParts(reply.content, turnSources(messages, { 1: first }, 3)).find(part => part.target).target.kind, "resource");
});

test("source explorer groups only actual excerpts and opens verified block anchors", () => {
    const doc = { owner: "example.notes", type: "document", id: "doc" };
    const block = { ...doc, type: "block", id: "a" };
    const docAddress = "milo://example.notes/document/doc";
    const blockAddress = "milo://example.notes/block/a";
    const excerpt = { version: 1, ref: doc, revision: "r1", supported: true, fragmentId: "a", kind: "text", text: "<script>untrusted</script>", partial: false };
    const other = { ...excerpt, ref: block, text: "Block" };
    const receipt = { graph: { ...graph, seed: doc, nodes: [
        { resource: { ref: doc, title: "Doc", revision: "r1" }, depth: 0 },
        { resource: { ref: block, title: "Block", revision: "r1" }, depth: 1 }],
        edges: [{ source: doc, target: block, kind: "contains" }] },
        content: { fragments: [other, excerpt], truncated: false, incomplete: false } };
    const groups = receiptSourceGroups(receipt);
    assert.deepEqual(groups.map(g => [g.address, g.passages.map(p => p.order)]), [[docAddress, [2]], [blockAddress, [1]]]);
    assert.equal(groups[0].passages[0].excerpt.text, "<script>untrusted</script>");
    assert.equal(fragmentNavigationAddress(receipt, excerpt), blockAddress);
    assert.equal(fragmentNavigationAddress(receipt, { ...excerpt, fragmentId: "fake" }), docAddress);
    assert.equal(fragmentNavigationAddress({ ...receipt, graph: { ...receipt.graph, edges: [] } }, excerpt), docAddress);
    assert.equal(fragmentNavigationAddress({ ...receipt, graph: { ...receipt.graph, nodes: receipt.graph.nodes.map(n => n.depth ? { ...n, resource: { ...n.resource, revision: "r2" } } : n) } }, excerpt), docAddress);
    assert.equal(fragmentNavigationAddress(receipt, other), blockAddress);
    assert.ok(!readFileSync(new URL("../src/lib/modules/agent/context-inspector.svelte", import.meta.url), "utf8").includes("{@html"));
});

test("context budget receipt rejects impossible counts and unapproved reads", () => {
    const budget = { providerCalls: 2, contentReads: 0, elapsedMillis: 0 };
    for (const patch of [
        { providerCalls: 193 }, { providerCalls: -1 }, { providerCalls: 1.5 },
        { elapsedMillis: 30001 }, { elapsedMillis: -1 },
        { contentReads: 1 }, { contentReads: 5 }, { extra: true },
    ]) {
        assert.throws(() => decodeCompletion(raw({ ...context, budget: { ...budget, ...patch } }), request));
    }
    const receipt = decodeCompletion(raw({ ...context, budget }), request).receipt;
    assert.deepEqual(receipt.budget, budget);
    assert.deepEqual(turnSources([reply], { 0: receipt }, 0), []);
    assert.deepEqual(turnSources([{ role: "user", content: "Q" }, reply], { 1: receipt }, 2), []);
});

test("record passages require an approved block dependency and containment for navigation",()=>{
 const record={owner:"pavlith.document",type:"record",id:"record"};const block={...record,type:"block",id:"block"};
 const excerpt={version:1,ref:record,revision:"4:2:p2",supported:true,fragmentId:block.id,kind:"text",text:"Excerpt",partial:false,dependencies:[{ref:block,revision:"2"}]};
 const receipt={graph:{nodes:[{resource:{ref:record,title:"Record",revision:excerpt.revision}},{resource:{ref:block,title:"Block",revision:"2"}}],edges:[{source:record,target:block,kind:"contains"}]},content:{fragments:[excerpt]}};
 assert.equal(fragmentNavigationAddress(receipt,excerpt),"milo://pavlith.document/block/block");
 const stale={...excerpt,dependencies:[{ref:block,revision:"1"}]};assert.equal(fragmentNavigationAddress({...receipt,content:{fragments:[stale]}},stale),"milo://pavlith.document/record/record");
 assert.equal(fragmentNavigationAddress({...receipt,graph:{...receipt.graph,edges:[]}},excerpt),"milo://pavlith.document/record/record");
 const unapproved={...excerpt,dependencies:[]};assert.equal(fragmentNavigationAddress({...receipt,content:{fragments:[unapproved]}},unapproved),"milo://pavlith.document/record/record");
});
