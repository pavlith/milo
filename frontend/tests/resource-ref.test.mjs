import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { parseResourceRef, resourceURI, validResourceRef } from "../../sdk/typescript/resource.ts";

const cases = JSON.parse(readFileSync(new URL("../../sdk/go/protocol/testdata/resource-refs.json", import.meta.url), "utf8"));

test("resource references use the same canonical contract as Go", () => {
    for (const { uri, ...ref } of cases.valid) {
        assert.equal(validResourceRef(ref), true);
        assert.equal(resourceURI(ref), uri);
        assert.deepEqual(parseResourceRef(uri), ref);
    }
    for (const uri of cases.invalid) {
        assert.equal(parseResourceRef(uri), undefined, uri);
    }
    for (const value of [null, {}, [], { owner: "example.notes", type: "block", id: 1 }]) {
        assert.equal(validResourceRef(value), false);
    }
    assert.equal(resourceURI({ owner: "", type: "", id: "" }), "");
});
