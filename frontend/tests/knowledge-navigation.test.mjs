import assert from "node:assert/strict";
import test from "node:test";
import { graphAction, graphEditorTarget, graphNavigation, graphEditorID, globalGraphEditorID, openGraphID, openGlobalGraphID, knowledgeOwner } from "../src/lib/modules/knowledge/navigation.ts";

const address = "milo://example.notes/record/a";

test("local and global graph routes preserve stable editor identities", () => {
    assert.deepEqual(graphEditorTarget(address), { editorTypeId: graphEditorID, resource: address });
    assert.deepEqual(graphEditorTarget(), { editorTypeId: globalGraphEditorID });
    assert.deepEqual(graphAction(address), { id: openGraphID, args: { resource: address } });
    assert.deepEqual(graphAction(), { id: openGlobalGraphID });
    for (const bad of ["", "https://example.com", address + "/extra"]) {
        assert.throws(() => graphEditorTarget(bad));
        assert.throws(() => graphAction(bad));
    }
});

test("graph navigation invokes only trusted actions and forwards cancellation", async () => {
    const calls = [];
    const route = graphNavigation({ invoke: async (...args) => { calls.push(args); return true; } });
    const request = new AbortController();
    await route.local(address, request.signal);
    await route.global();
    assert.deepEqual(calls, [
        [graphAction(address), knowledgeOwner, { signal: request.signal }],
        [graphAction(), knowledgeOwner, { signal: undefined }],
    ]);
    request.abort();
    await assert.rejects(route.local(address, request.signal), { name: "AbortError" });
    await assert.rejects(route.local("invalid"));
    assert.equal(calls.length, 2);
});

test("unavailable actions and cancelled in-flight routes do not report success", async () => {
    await assert.rejects(graphNavigation({ invoke: async () => false }).global(), /Graph unavailable/);
    const request = new AbortController();
    const route = graphNavigation({ invoke: async () => { request.abort(); return true; } });
    await assert.rejects(route.local(address, request.signal), { name: "AbortError" });
});
