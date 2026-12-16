import assert from "node:assert/strict";
import test from "node:test";
import { checkedContent } from "@milo-platform/editor/schema";
import { emptyDocument } from "@milo-platform/editor/document";
import { assignBlockIDs, blockIDs } from "@milo-platform/editor/blocks";

test("Shared editor accepts starter kit and tables", () => {
    assert.equal(checkedContent(emptyDocument()).type, "doc");
    const paragraph = { type: "paragraph", content: [{ type: "text", text: "Milo", marks: [{ type: "bold" }] }] };
    const table = { type: "table", content: [{ type: "tableRow", content: [{ type: "tableCell", content: [paragraph] }] }] };
    const result = checkedContent({ version: 1, content: { type: "doc", content: [paragraph, table] } });
    assert.equal(result.content[0].content[0].marks[0].type, "bold");
    assert.equal(result.content[1].type, "table");
    assert.equal(Object.hasOwn(result.content[1].content[0].content[0].attrs, "align"), false);
});

test("Shared editor rejects unknown nodes, marks, attributes and unsafe table widths", () => {
    for (const node of [
        { type: "resourceReference", attrs: { id: "x" } },
        { type: "paragraph", attrs: { blockId: "x" } },
        { type: "paragraph", content: [{ type: "text", text: "x", marks: [{ type: "link", attrs: { href: "javascript:alert(1)" } }] }] },
        { type: "heading", attrs: { level: 7 } },
        { type: "table", content: [{ type: "tableRow", content: [{ type: "tableCell", attrs: { colwidth: ["x"] }, content: [{ type: "paragraph" }] }] }] },
    ]) assert.throws(() => checkedContent({ version: 1, content: { type: "doc", content: [node] } }));
});

test("Shared editor schema round-trips block IDs and inert resource references", () => {
    const id = "a".repeat(32);
    const uri = "milo://example.notes/block/abc";
    const reference = { type: "resourceReference", attrs: { uri, label: "<local resource>" } };
    const document = { version: 1, content: { type: "doc", content: [
        { type: "paragraph", attrs: { blockId: id }, content: [reference] },
    ] } };
    const json = checkedContent(document);
    assert.equal(json.content[0].attrs.blockId, id);
    // ProseMirror may represent attrs with a null prototype; the contract
    // is the persisted JSON, not the engine's object prototype.
    assert.deepEqual(JSON.parse(JSON.stringify(json.content[0].content[0])), reference);
    assert.deepEqual([...blockIDs({ version: 1, content: json })], [id]);
    for (const attrs of [
        { uri: "javascript:alert(1)", label: "x" },
        { uri: uri + "/extra", label: "x" },
        { uri, label: "" },
        { uri, label: "bad\nlabel" },
        { uri, label: "x".repeat(257) },
    ]) {
        assert.throws(() => checkedContent({ version: 1, content: { type: "doc", content: [
            { type: "paragraph", content: [{ type: "resourceReference", attrs }] },
        ] } }));
    }
    const duplicate = { version: 1, content: { type: "doc", content: [
        { type: "paragraph", attrs: { blockId: id } },
        { type: "heading", attrs: { blockId: id, level: 2 } },
    ] } };
    assert.throws(() => checkedContent(duplicate));
    const draft = assignBlockIDs(emptyDocument(), () => id);
    assert.equal(checkedContent(draft).content[0].attrs.blockId, id);
});


test("Tiptap 3 keeps the existing document schema and rejects newly enabled marks", () => {
    const list = { type: "orderedList", attrs: { start: 2 }, content: [
        { type: "listItem", content: [{ type: "paragraph", content: [{ type: "text", text: "Milo" }] }] },
    ] };
    const result = checkedContent({ version: 1, content: { type: "doc", content: [list] } });
    assert.equal(result.content[0].attrs.start, 2);
    assert.equal(Object.hasOwn(result.content[0].attrs, "type"), false);
    assert.throws(() => checkedContent({ version: 1, content: { type: "doc", content: [
        { ...list, attrs: { start: 2, type: "a" } },
    ] } }));
    assert.throws(() => checkedContent({ version: 1, content: { type: "doc", content: [
        { type: "paragraph", content: [{ type: "text", text: "Milo", marks: [{ type: "underline" }] }] },
    ] } }));
});
