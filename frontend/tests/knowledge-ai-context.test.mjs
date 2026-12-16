import assert from "node:assert/strict";
import test from "node:test";
import { parseAIContext, validAIContextRequest } from "../src/lib/modules/knowledge/ai-context.ts";

const a = { owner: "example.notes", type: "document", id: "a" };
const b = { owner: "example.tasks", type: "task", id: "b" };
const q = { version: 1, seed: a, depth: 1, direction: "outgoing", maxNodes: 4, maxEdges: 4, maxBytes: 4096 };
const result = () => ({ version: 1, seed: a, nodes: [
    { resource: { ref: a, title: "Note", revision: "r1" }, depth: 0 },
    { resource: { ref: b, title: "Task", revision: "r2" }, depth: 1 },
], edges: [{ source: a, target: b, kind: "references" }], truncated: false, incomplete: false, incomingIndexed: false });
const parse = (r, request = q) => parseAIContext(JSON.stringify(r), request);

test("AI context validates bounded requests without accepting caller grants", () => {
    assert.equal(validAIContextRequest(q), true);
    for (const patch of [{ version: 2 }, { depth: 3 }, { depth: null }, { maxNodes: 33 }, { maxEdges: 65 },
        { maxBytes: 12001 }, { maxBytes: 0 }, { direction: "all" }, { approved: true }, { seed: { ...a, id: "bad/id" } }]) {
        assert.equal(validAIContextRequest({ ...q, ...patch }), false);
    }
});
test("AI context accepts canonical sources and rejects disconnected, foreign or extra data", () => {
    assert.deepEqual(parse(result()), result());
    const multiple = result();
    multiple.edges.push({ ...multiple.edges[0], kind: "contains" });
    assert.ok(parse(multiple));
    for (const mutate of [
        r => r.version = 2, r => r.incomingIndexed = true, r => r.nodes.push(r.nodes[0]),
        r => r.nodes[1].depth = 0, r => r.nodes[1].resource.title = "",
        r => r.nodes[1].resource.body = "private", r => r.edges = null,
        r => r.edges = [], r => r.edges.push(r.edges[0]),
        r => r.edges[0] = { source: a, target: { ...b, id: "unknown" }, kind: "references" },
        r => r.edges[0] = { source: b, target: a, kind: "references" },
    ]) {
        const bad = result(); mutate(bad); assert.equal(parse(bad), undefined);
    }
});
test("incoming and seed-only context preserve direction, and wire bytes are bounded", () => {
    const incoming = result();
    incoming.incomingIndexed = true;
    incoming.edges[0] = { source: b, target: a, kind: "references" };
    assert.ok(parse(incoming, { ...q, direction: "incoming" }));
    incoming.nodes.pop(); incoming.edges = [];
    assert.ok(parse(incoming, { ...q, direction: "incoming", depth: 0 }));
    const raw = JSON.stringify(result()) + " ".repeat(1024);
    assert.equal(parseAIContext(raw, { ...q, maxBytes: 1024 }), undefined);
});
