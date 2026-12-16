import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { validResourceRelation, resourceRelationKey } from "../../sdk/typescript/resource.ts";

const cases = JSON.parse(readFileSync(new URL("../../sdk/go/protocol/testdata/resource-relations.json", import.meta.url), "utf8"));

test("resource relations share the Go contract and preserve direction and predicate", () => {
    const keys = new Set();
    for (const edge of cases.valid) {
        assert.equal(validResourceRelation(edge, edge.source), true);
        assert.equal(validResourceRelation(edge, edge.target), false);
        const key = resourceRelationKey(edge);
        assert.ok(key && !keys.has(key));
        keys.add(key);
    }
    for (const edge of [...cases.invalid, null, [], {}, "edge"]) {
        assert.equal(validResourceRelation(edge), false);
        assert.equal(resourceRelationKey(edge), "");
    }
});
