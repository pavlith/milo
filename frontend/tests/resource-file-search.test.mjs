import assert from "node:assert/strict";
import test from "node:test";
import { searchResourceFiles, parseReferenceProviderInfo } from "../../sdk/typescript/integrations.ts";
import { filterSlash, slashCommands } from "@milo-platform/editor/slash-commands";

const provider = { owner: "example.drive", type: "entry" };
test("file search is discovered only with a resolver", () => {
    const operations = ["search", "open", "file-search"];
    assert.equal(parseReferenceProviderInfo({ ...provider, operations }), undefined);
    assert.ok(parseReferenceProviderInfo({ ...provider, operations: [...operations, "resolve"] }));
});
test("file search routes typed filters and preserves the cursor", async () => {
    const api = {
        available: async (cap, op) => cap.provider === provider.owner && op === "file-search",
        call: async (_cap, op, input) => {
            assert.equal(op, "file-search");
            assert.deepEqual(input, { kind: "image", search: "media", after: "cursor" });
            return { items: [{ id: "one", name: "Image" }], next: "next" };
        },
    };
    const page = await searchResourceFiles(api, provider, "image", " media ", "cursor");
    assert.equal(page.items[0].uri, "milo://example.drive/entry/one");
    assert.equal(page.next, "next");
    await assert.rejects(searchResourceFiles(api, provider, "folder", "media"));
});
test("slash menu discovers dedicated image and file commands", () => {
    const labels = Object.fromEntries(slashCommands.map(item => [item.id, item.id]));
    assert.deepEqual(filterSlash("image", labels), ["image"]);
    assert.deepEqual(filterSlash("file", labels), ["file"]);
});
