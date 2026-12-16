import assert from "node:assert/strict";
import test from "node:test";
import { importResourceFile } from "../../sdk/typescript/integrations.ts";
const provider = { owner: "example.drive", type: "entry" };
const file = new File(["hello"], "Note.txt", { type: "text/plain" });
test("file import uses one bounded stage and returns the canonical receipt", async () => {
    const calls = [];
    const api = { available: async () => true, call: async (_cap, _op, input) => {
        calls.push(input);
        return input.phase === "finish" ? { ref: { ...provider, id: "new" }, name: file.name } : null;
    }};
    const match = await importResourceFile(api, provider, "file", file);
    assert.equal(match.uri, "milo://example.drive/entry/new");
    assert.deepEqual(calls.map(x => x.phase), ["begin", "write", "finish"]);
    assert.ok(calls.every(x => x.token === calls[0].token));
    assert.equal(calls[1].data, btoa("hello"));
});
test("failed stage is cancelled, never attached", async () => {
    const calls = [];
    const api = { available: async () => true, call: async (_cap, _op, input) => {
        calls.push(input.phase);
        if (input.phase === "write") throw Error("failure");
        return null;
    }};
    await assert.rejects(importResourceFile(api, provider, "file", file), /failure/);
    assert.deepEqual(calls, ["begin", "write", "cancel"]);
});
