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
