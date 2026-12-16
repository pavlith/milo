import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { parseResourceDescriptor, validResourceProjection } from "../../sdk/typescript/resource.ts";

const cases = JSON.parse(readFileSync(new URL("../../sdk/go/protocol/testdata/resource-descriptors.json", import.meta.url), "utf8"));

test("resource descriptors share the Go contract and bind the requested identity", () => {
    for (const value of cases.valid) {
        assert.deepEqual(parseResourceDescriptor(value, value.ref), value);
        assert.equal(parseResourceDescriptor(value, { ...value.ref, id: value.ref.id + "x" }), undefined);
        if (value.status === "available") assert.equal(validResourceProjection(value.resource), true);
    }
    for (const value of cases.invalid) assert.equal(parseResourceDescriptor(value), undefined);
    for (const value of [null, [], {}, 1, "available"]) assert.equal(parseResourceDescriptor(value), undefined);
});

test("projection bounds use UTF-8 bytes and reject unpaired surrogates", () => {
    const projection = cases.valid[0].resource;
    assert.equal(validResourceProjection({ ...projection, title: "я".repeat(256) }), true);
    assert.equal(validResourceProjection({ ...projection, title: "я".repeat(257) }), false);
    assert.equal(validResourceProjection({ ...projection, title: "\ud800" }), false);
    assert.equal(validResourceProjection({ ...projection, revision: "" }), true);
});
