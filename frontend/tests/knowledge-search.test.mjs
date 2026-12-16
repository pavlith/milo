import assert from "node:assert/strict";
import test from "node:test";
import { parseKnowledgeSearch, knowledgeSearchItems, openSearchResourceID } from "../src/lib/modules/knowledge/search-data.ts";

const ref = { owner: "example.notes", type: "block", id: "one:two" };
const resource = { ref, title: "Paragraph", revision: "4" };
const hit = { resource, match: "content", snippet: "Verified text", partial: true };
const raw = { items: [hit], incomplete: true, truncated: false };
test("knowledge search reconstructs canonical actions without trusting wire routes", () => {
    const parsed = parseKnowledgeSearch({ ...raw, items: [{ ...hit, action: { id: "evil.open" } }] }, 25);
    const [item] = knowledgeSearchItems(parsed, "milo.knowledge.open-graph");
    assert.equal(item.resource, "milo://example.notes/block/one:two");
    assert.deepEqual(item.action, { id: openSearchResourceID, args: { resource: item.resource } });
    assert.deepEqual(item.detailAction, { id: "milo.knowledge.open-graph", args: { resource: item.resource } });
    assert.match(item.description, /Verified text/);
    assert.equal(parsed.incomplete, true);
    assert.equal(knowledgeSearchItems(parseKnowledgeSearch(raw, 25), "milo.knowledge.open-graph")[0].id, item.id);
});
test("knowledge search rejects malformed, oversized and duplicate results", () => {
    for (const bad of [
        { ...raw, items: [hit, hit] },
        { ...raw, items: [{ ...hit, match: "other" }] },
        { ...raw, items: [{ ...hit, resource: { ...resource, revision: "" } }] },
        { ...raw, items: [{ ...hit, snippet: "界".repeat(172) }] },
        { ...raw, items: [{ ...hit, snippet: "abc\u0000" }] },
        { ...raw, items: [{ ...hit, partial: "yes" }] },
        { ...raw, incomplete: "true" },
    ]) assert.throws(() => parseKnowledgeSearch(bad, 25));
    assert.throws(() => parseKnowledgeSearch(raw, 0));
});
