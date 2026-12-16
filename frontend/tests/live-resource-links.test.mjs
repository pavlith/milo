import assert from "node:assert/strict";
import test from "node:test";
import { liveResourceLinks } from "../../sdk/typescript/integrations.ts";
import { readFileSync } from "node:fs";
const uri = "milo://example.notes/record/one";
const waitFor = async condition => {
    const end = Date.now() + 2000;
    while (!condition()) {
        if (Date.now() > end) throw Error("Timed out waiting for resource refresh");
        await new Promise(resolve => setTimeout(resolve, 5));
    }
};
test("live links deduplicate, refresh titles and recover from missing and unavailable", async () => {
    let calls = 0, status = "available", title = "Initial";
    const api = {
        discoverReferences: async () => [{ owner: "example.notes", type: "record", operations: ["search", "open", "resolve"], presentation: { icon: "table" } }],
        resolveResources: async refs => {
            calls++; assert.equal(refs.length, 1);
            return refs.map(ref => status === "available" ? { ref, status, resource: { ref, title, revision: "" } } : { ref, status });
        },
    };
    const subscribe = liveResourceLinks(api, 30);
    const a = [], b = [];
    const stopA = subscribe(uri, value => a.push(value)), stopB = subscribe(uri, value => b.push(value));
    try {
        await waitFor(() => a.length && b.length);
        assert.equal(calls, 1);
        assert.deepEqual(a[0], { status: "available", title: "Initial", icon: "table", typeTitle: undefined, revision: "" });
        title = "Renamed";
        await waitFor(() => a.at(-1)?.title === "Renamed");
        status = "missing";
        await waitFor(() => a.at(-1)?.status === "missing");
        status = "unavailable";
        await waitFor(() => a.at(-1)?.status === "unavailable");
        status = "available";
        await waitFor(() => a.at(-1)?.status === "available");
        assert.deepEqual(a.at(-1), b.at(-1));
    } finally { stopA(); stopB(); }
    const before = calls;
    await new Promise(resolve => setTimeout(resolve, 50));
    assert.equal(calls, before);
});
test("disposing a live link rejects late results", async () => {
    let finish, signal;
    const api = {
        discoverReferences: async () => [],
        resolveResources: (refs, request) => {
            signal = request;
            return new Promise(resolve => { finish = () => resolve(refs.map(ref => ({ ref, status: "missing" }))); });
        },
    };
    const values = [];
    const stop = liveResourceLinks(api)(uri, value => values.push(value));
    try { await waitFor(() => finish); } finally { stop(); }
    assert.equal(signal.aborted, true);
    finish();
    await new Promise(resolve => setTimeout(resolve, 0));
    assert.deepEqual(values, []);
});
test("inline presentation has no document mutation path", () => {
    const source = readFileSync(new URL("../../pkgs/editor/src/reference-node-view.ts", import.meta.url), "utf8");
    assert.match(source, /ignoreMutation\(\) \{ return true; \}/);
    assert.doesNotMatch(source, /\.dispatch\(|\.setNodeMarkup\(|\.updateAttributes\(/);
});
