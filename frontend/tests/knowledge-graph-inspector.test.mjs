import assert from "node:assert/strict";
import test from "node:test";
import { graphNeighbors } from "../src/lib/modules/knowledge/graph-data.ts";

test("node inspection preserves edge direction, kinds and local scope", () => {
    const ref = id => ({ owner: "example.notes", type: "record", id });
    const node = (id, depth) => ({ resource: { ref: ref(id), title: id, revision: "" }, depth });
    const edge = (source, target, kind) => ({ source: ref(source), target: ref(target), kind });
    const graph = { seed: ref("a"), nodes: [node("a",0), node("b",1), node("c",1)],
        edges: [edge("a","b","references"), edge("a","b","contains"), edge("c","a","references")],
        truncated: false, incomplete: false, incomingIndexed: true };
    const address = id => "milo://example.notes/record/" + id;
    assert.deepEqual(graphNeighbors(graph, address("a")), {
        incoming: [{ id: address("c"), title: "c", kind: "references" }],
        outgoing: [{ id: address("b"), title: "b", kind: "references" }, { id: address("b"), title: "b", kind: "contains" }],
    });
    assert.deepEqual(graphNeighbors(graph, address("unknown")), { incoming: [], outgoing: [] });
});
