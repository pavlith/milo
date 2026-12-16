import assert from "node:assert/strict";
import test from "node:test";
import { readFileSync } from "node:fs";
import { normalizeCellValue, normalizeCellChanges, validCellValue } from "../src/cell-values.ts";

const cases = JSON.parse(readFileSync(new URL("../../testdata/cell-values.json", import.meta.url), "utf8"));
test("collection scalar contract matches Go fixtures", () => {
    for (const [index, item] of cases.entries()) {
        let valid = false;
        try {
            const value = JSON.parse(item.raw);
            const normalized = normalizeCellValue(item.kind, value);
            assert.equal(validCellValue(item.kind, normalized), true);
            assert.equal(Object.is(normalized, -0), false);
            valid = true;
        } catch (error) {
            if (!(error instanceof SyntaxError || error instanceof TypeError)) throw error;
        }
        assert.equal(valid, item.valid, "fixture " + index + " (" + item.kind + ")");
    }
    for (const value of [undefined, NaN, Infinity, -Infinity, new Date(), {}, []]) {
        assert.equal(validCellValue("number", value), false);
    }
});

test("sparse cell changes distinguish clear, zero, false and empty string", () => {
    const ids = ["a", "b", "c"].map(letter => letter.repeat(32));
    const properties = ids.map((id, i) => ({ id, kind: ["number", "checkbox", "text"][i] }));
    const patch = ids.map((propertyId, i) => ({ propertyId, value: [0, false, ""][i] }));
    assert.deepEqual(normalizeCellChanges(properties, patch), patch);
    assert.deepEqual(normalizeCellChanges(properties, [{ propertyId: ids[2], value: null }]), [{ propertyId: ids[2], value: null }]);
    for (const invalid of [[], [patch[0], patch[0]], [{ propertyId: ids[0] }], [{ propertyId: ids[1], value: "false" }],
        [{ propertyId: "d".repeat(32), value: null }]]) {
        assert.throws(() => normalizeCellChanges(properties, invalid), TypeError);
    }
    assert.throws(() => normalizeCellChanges([...properties, properties[0]], patch), TypeError);
});
