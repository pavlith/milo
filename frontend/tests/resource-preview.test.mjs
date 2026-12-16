import assert from "node:assert/strict";
import test from "node:test";
import { parseResourcePreview, previewResource } from "../../sdk/typescript/integrations.ts";
const ref = { owner: "example.notes", type: "record", id: "one" };
const uri = "milo://example.notes/record/one";
const fields = [{ label: { en: "Status", ru: "Статус" }, value: "Ready" }];
test("preview accepts only bounded plain-text fields for the requested resource", () => {
    assert.deepEqual(parseResourcePreview({ ref, fields }, ref), { ref, fields });
    for (const value of [
        { ref: { ...ref, id: "other" }, fields },
        { ref, fields, action: "open" },
        { ref, fields: Array(9).fill(fields[0]) },
        { ref, fields: [{ ...fields[0], value: "a".repeat(513) }] },
        { ref, fields: [{ ...fields[0], value: "a\u0000b" }] },
    ]) assert.equal(parseResourcePreview(value, ref), undefined);
});
test("preview is optional, uses exact identity and respects abort", async () => {
    const api = { available: async () => false, call: async () => { throw Error("unexpected call"); } };
    assert.deepEqual(await previewResource(api, uri), []);
    api.available = async (capability, operation) => {
        assert.equal(capability.provider, ref.owner);
        assert.equal(capability.resourceType, ref.type);
        assert.equal(operation, "preview");
        return true;
    };
    api.call = async (_capability, operation, input) => {
        assert.equal(operation, "preview");
        assert.deepEqual(input, { id: ref.id });
        return { ref, fields };
    };
    assert.deepEqual(await previewResource(api, uri), fields);
    const request = new AbortController();
    request.abort();
    await assert.rejects(previewResource(api, uri, request.signal), { name: "AbortError" });
});
