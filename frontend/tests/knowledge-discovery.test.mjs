import assert from "node:assert/strict";
import test from "node:test";
import { resourceAddress } from "../src/lib/modules/knowledge/discovery.ts";

test("knowledge discovery accepts only canonical owner-bound search addresses", () => {
    const owner = "example.notes";
    const address = "milo://example.notes/block/abc";
    assert.equal(resourceAddress({ owner, resource: address }), address);
    for (const resource of [undefined, "abc", address + "\n", address + "/x", address + "?x", address + "%20", "milo://other.notes/block/abc"]) {
        assert.equal(resourceAddress({ owner, resource }), undefined);
    }
});

import { graphNodes } from "../src/lib/modules/knowledge/graph-data.ts";
test("graph live metadata preserves canonical identity and represents unavailable nodes", () => {
    const ref = { owner: "example.notes", type: "record", id: "one" };
    const id = "milo://example.notes/record/one";
    const graph = { seed: ref, nodes: [{ resource: { ref, title: "Snapshot", revision: "1" }, depth: 0 }],
        edges: [], truncated: false, incomplete: false, incomingIndexed: true };
    const live = new Map([[id, { status: "available", title: "Renamed", icon: "table", typeTitle: { en: "Record", ru: "Запись" } }]]);
    assert.deepEqual(graphNodes(graph, new Map(), "ru", live)[0],
        { id, label: "Renamed", depth: 0, group: "example.notes/record", detail: "Запись", icon: "table", status: undefined });
    for (const status of ["missing", "unavailable"]) {
        live.set(id, { status });
        const node = graphNodes(graph, new Map(), "en", live)[0];
        assert.equal(node.id, id);
        assert.equal(node.label, ref.id);
        assert.equal(node.status, status === "missing" ? "Resource missing" : "Resource unavailable");
    }
});
