import assert from "node:assert/strict";
import test from "node:test";
import { pluginIntegrations, resolveResource, resolveResources } from "../../sdk/typescript/integrations.ts";

const ref = id => ({ owner: "example.notes", type: "record", id: String(id) });
const descriptor = ref => ({ ref, status: "available", resource: { ref, title: ref.id, revision: "" } });

test("resource resolver bounds batches, deduplicates and preserves selection order", async () => {
    const batches = [];
    const api = pluginIntegrations(async (method, params) => {
        assert.equal(method, "integration.resolve");
        batches.push(params.refs);
        return params.refs.map(descriptor);
    });
    const refs = [ref(3), ...Array.from({ length: 10 }, (_, i) => ref(i)), ref(3)];
    assert.deepEqual(await resolveResources(api, refs), refs.map(descriptor));
    assert.deepEqual(batches.map(batch => batch.length), [8, 2]);
    assert.deepEqual(await resolveResource(api, ref(1)), descriptor(ref(1)));
    assert.deepEqual(await resolveResources(api, []), []);
    await assert.rejects(resolveResources(api, Array.from({ length: 65 }, (_, i) => ref(i))), /Invalid resource selection/);
});

test("resource resolver rejects foreign results, stale metadata and aborted batches", async () => {
    const foreign = pluginIntegrations(async () => [descriptor(ref(2))]);
    await assert.rejects(resolveResource(foreign, ref(1)), /Invalid resource descriptor/);
    const invalid = pluginIntegrations(async () => [{ ...descriptor(ref(1)), status: "missing" }]);
    await assert.rejects(resolveResource(invalid, ref(1)), /Invalid resource descriptor/);
    const missing = pluginIntegrations(async () => [{ ref: ref(1), status: "missing" }]);
    assert.deepEqual(await resolveResource(missing, ref(1)), { ref: ref(1), status: "missing" });
    const controller = new AbortController();
    const aborted = pluginIntegrations(async (_method, params) => {
        controller.abort();
        return params.refs.map(descriptor);
    });
    await assert.rejects(resolveResources(aborted, [ref(1)], controller.signal), { name: "AbortError" });
});
