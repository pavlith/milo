import assert from "node:assert/strict";
import test from "node:test";
import { readResourceMedia, parseReferenceProviderInfo } from "../../sdk/typescript/integrations.ts";

const ref = { owner: "example.drive", type: "entry", id: "image" };
const uri = "milo://example.drive/entry/image";
const first = { ref, revision: "1", mime: "image/png", size: 10, data: btoa("\u0089PNG\r\n\x1a\n"), next: 8 };
const last = { ...first, data: btoa("ab"), next: 10 };

test("media discovery requires an explicit resolver and opt-in", () => {
    const provider = { owner: ref.owner, type: ref.type, operations: ["search", "open", "media-read"] };
    assert.equal(parseReferenceProviderInfo(provider), undefined);
    assert.ok(parseReferenceProviderInfo({ ...provider, operations: [...provider.operations, "resolve"] }));
});
test("media reading binds every chunk to the requested identity and revision", async () => {
    const calls = [];
    const api = {
        available: async (cap, op) => cap.provider === ref.owner && cap.resourceType === ref.type && op === "media-read",
        call: async (_cap, _op, input) => { calls.push(input); return input.offset ? last : first; },
    };
    const result = await readResourceMedia(api, uri);
    assert.equal(result.mime, "image/png");
    assert.equal(result.bytes.length, 10);
    assert.deepEqual(calls, [{ id: ref.id, revision: "", offset: 0 }, { id: ref.id, revision: "1", offset: 8 }]);
    for (const bad of [{ ...last, revision: "2" }, { ...last, size: 11 }, { ...last, mime: "image/svg+xml" },
        { ...last, ref: { ...ref, id: "other" } }, { ...last, next: 8 }]) {
        api.call = async (_cap, _op, input) => input.offset ? bad : first;
        await assert.rejects(readResourceMedia(api, uri));
    }
    const controller = new AbortController();
    controller.abort();
    await assert.rejects(readResourceMedia(api, uri, controller.signal), { name: "AbortError" });
});
