import assert from "node:assert/strict";
import test from "node:test";
import { emptyDocument, parseDocument, serializeDocument, maxDocumentBytes } from "../../pkgs/editor/src/document.ts";
import { connectEditor } from "../../pkgs/editor/src/adapter.ts";

test("rich document preserves Tiptap nodes, marks and extension attributes", () => {
    const value = { version: 1, content: { type: "doc", content: [
        { type: "paragraph", attrs: { blockId: "a1" }, content: [{ type: "text", text: "Milo", marks: [{ type: "bold" }] }] },
        { type: "resourceReference", attrs: { ref: { owner: "example.notes", type: "block", id: "b2" } } },
        { type: "table", content: [{ type: "tableRow", content: [{ type: "tableCell", content: [{ type: "paragraph" }] }] }] },
    ] } };
    const roundtrip = parseDocument(serializeDocument(value));
    assert.deepEqual(roundtrip, value);
    roundtrip.content.content[0].attrs.blockId = "changed";
    assert.equal(value.content.content[0].attrs.blockId, "a1");
    assert.deepEqual(parseDocument(serializeDocument(emptyDocument())), emptyDocument());
});

test("rich document rejects invalid envelopes and unbounded structures", () => {
    for (const text of [
        '{"version":2,"content":{"type":"doc"}}',
        '{"version":1,"content":{"type":"paragraph"}}',
        '{"version":1,"content":{"type":"doc","content":[{"type":"text"}]}}',
        '{"version":1,"content":{"type":"doc","content":[{"type":"doc"}]}}',
        '{"version":1,"content":{"type":"doc","attrs":{"__proto__":{}}}}',
        '{"version":1,"content":{"type":"doc","attrs":{"n":1e999}}}',
        " ".repeat(maxDocumentBytes + 1),
    ]) assert.throws(() => parseDocument(text));
    let node = { type: "paragraph" };
    for (let i = 0; i < 80; i++) node = { type: "blockquote", content: [node] };
    assert.throws(() => serializeDocument({ version: 1, content: { type: "doc", content: [node] } }));
});

function fixture() {
    const controller = new AbortController();
    const changes = [];
    let destroys = 0;
    let document = emptyDocument();
    const handle = {
        getDocument: () => document,
        setDocument: value => { document = value; },
        setEditable() {},
        focus() {},
        destroy() { destroys++; },
    };
    return { controller, changes, handle, destroys: () => destroys, options: {
        element: {}, document, editable: true, signal: controller.signal,
        onChange: value => changes.push(value),
    } };
}

test("adapter isolates document ownership and stops changes after disposal", async () => {
    const f = fixture();
    let notify;
    const editor = await connectEditor(options => { notify = options.onChange; return f.handle; }, f.options);
    const value = emptyDocument();
    editor.setDocument(value);
    value.content.content[0].type = "heading";
    assert.equal(editor.getDocument().content.content[0].type, "paragraph");
    notify(value);
    assert.equal(f.changes.length, 1);
    f.controller.abort();
    editor.destroy();
    notify(value);
    assert.equal(f.changes.length, 1);
    assert.equal(f.destroys(), 1);
    assert.throws(() => editor.getDocument());
});

test("adapter destroys a late asynchronous mount exactly once", async () => {
    const f = fixture();
    let finish;
    const pending = connectEditor(() => new Promise(resolve => { finish = resolve; }), f.options);
    f.controller.abort();
    finish(f.handle);
    await assert.rejects(pending, { name: "AbortError" });
    assert.equal(f.destroys(), 1);
});
