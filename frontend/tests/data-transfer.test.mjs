import test from "node:test";
import assert from "node:assert/strict";
import { exportRows, importRows } from "../../pkgs/view/src/data/views/transfer.ts";

const id = "a".repeat(32);
const field = "b".repeat(32);
const schema = { collection: { id, revision: 3 }, fields: [{ id: field, name: "Done", kind: "checkbox" }] };

test("row packages preserve identity and cannot perform updates", () => {
    const row = { id, values: { [field]: false } };
    const text = exportRows(schema, [row]);
    const packageData = JSON.parse(text);
    packageData.rows[0].kind = "delete";
    assert.deepEqual(importRows(schema, JSON.stringify(packageData)).operations, [{ kind: "create", ...row }]);
    assert.throws(() => importRows(schema, exportRows(schema, [row, row])));
    assert.throws(() => importRows(schema, text.replace('"schemaRevision": 3', '"schemaRevision": 4')));
});

test("plain JSON creates fresh identities, rejects unknown fields, precision loss and excess rows", () => {
    const { operations } = importRows(schema, '[{"Done":false},{"Done":null}]');
    assert.notEqual(operations[0].id, operations[1].id);
    assert.deepEqual(operations.map(op => op.values[field]), [false, null]);
    for (const text of ['[{"owner":"x"}]', '[{"Done":9007199254740993}]', JSON.stringify(Array(101).fill({}))]) {
        assert.throws(() => importRows(schema, text));
    }
});
