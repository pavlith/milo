import assert from "node:assert/strict";
import test from "node:test";
import { actionJSON } from "@milo-platform/extension-ui/workspace";

test("action payloads preserve Unicode and respect the wire field and count limits", () => {
    const input = {
        text: "ASCII".repeat(75) + "é".repeat(57) + "русская строка".repeat(35) + "界🦊".repeat(230) + "\ud800",
    };
    for (const prefix of ["p", "part"]) {
        const parts = actionJSON(input, prefix);
        const values = Object.values(parts);
        assert.equal(JSON.stringify(input), values.join(""));
        assert.deepEqual(Object.keys(parts), values.map((_, i) => prefix + i));
        assert.ok(values.every(value => Buffer.byteLength(value) <= 512));
        assert.ok(values.every(value => !value.endsWith("\ud83e")));
    }
    assert.throws(() => actionJSON({ text: "🦊".repeat(2500) }), RangeError);
});
