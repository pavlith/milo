import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import test from "node:test";
import { sha256Fallback, checksum } from "../../plugins/document/frontend/src/checksum.ts";

test("document transfer checksum matches SHA-256 across padding and UTF-8 boundaries", async () => {
    const encoder = new TextEncoder();
    for (const data of ["", "abc", "Привет 🚀", ...[55,56,63,64,65,4096,32768,1048576].map(n => "a".repeat(n))]) {
        const bytes = encoder.encode(data);
        const expected = createHash("sha256").update(bytes).digest("hex");
        assert.equal(sha256Fallback(bytes), expected);
        assert.equal(await checksum(bytes), expected);
    }
    assert.throws(() => sha256Fallback(new Uint8Array(1048577)));
});
