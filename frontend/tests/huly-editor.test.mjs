import assert from "node:assert/strict";
import test from "node:test";
import { checkedContent } from "@milo-platform/editor-huly/schema";
import { emptyDocument } from "@milo-platform/editor/document";

test("Huly port accepts starter kit and tables", () => {
    assert.equal(checkedContent(emptyDocument()).type, "doc");
    const paragraph = { type: "paragraph", content: [{ type: "text", text: "Milo", marks: [{ type: "bold" }] }] };
    const table = { type: "table", content: [{ type: "tableRow", content: [{ type: "tableCell", content: [paragraph] }] }] };
    const result = checkedContent({ version: 1, content: { type: "doc", content: [paragraph, table] } });
    assert.equal(result.content[0].content[0].marks[0].type, "bold");
    assert.equal(result.content[1].type, "table");
});

test("Huly port rejects unknown nodes, marks, attributes and unsafe table widths", () => {
    for (const node of [
        { type: "resourceReference", attrs: { id: "x" } },
        { type: "paragraph", attrs: { blockId: "x" } },
        { type: "paragraph", content: [{ type: "text", text: "x", marks: [{ type: "link", attrs: { href: "javascript:alert(1)" } }] }] },
        { type: "heading", attrs: { level: 7 } },
        { type: "table", content: [{ type: "tableRow", content: [{ type: "tableCell", attrs: { colwidth: ["x"] }, content: [{ type: "paragraph" }] }] }] },
    ]) assert.throws(() => checkedContent({ version: 1, content: { type: "doc", content: [node] } }));
});
