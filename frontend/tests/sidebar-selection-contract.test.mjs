import assert from "node:assert/strict";
import test from "node:test";
import { singleSelectedResource } from "../../pkgs/view/src/state/selection.ts";

test("inspector accepts exactly one loaded selection and ignores stale or bulk keys", () => {
    const rows = [{ id: "a" }, { id: "b" }];
    const key = row => row.id;
    assert.equal(singleSelectedResource(rows, ["a"], key), "a");
    assert.equal(singleSelectedResource(rows, ["b"], key), "b");
    for (const selected of [[], ["missing"], ["a", "b"], ["a", "missing"]]) {
        assert.equal(singleSelectedResource(rows, selected, key), undefined);
    }
    assert.equal(singleSelectedResource([], ["a"], key), undefined);
});
