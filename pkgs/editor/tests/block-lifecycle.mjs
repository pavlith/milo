import assert from "node:assert/strict";
import test from "node:test";
import { getSchema } from "@tiptap/core";
import { EditorState } from "@tiptap/pm/state";
import { history, undo, redo } from "@tiptap/pm/history";
import { editorKit, checkedContent } from "../src/schema.ts";
import { BlockIdentity } from "../src/extensions.ts";
import { assignBlockIDs, blockIDs } from "../src/blocks.ts";

const first = "a".repeat(32), second = "b".repeat(32), third = "c".repeat(32);
const schema = getSchema(editorKit());
const paragraph = (blockId, text) => schema.nodes.paragraph.create({ blockId }, schema.text(text));
const ids = state => [...blockIDs({ version: 1, content: state.doc.toJSON() })];
const stateFor = (...nodes) => EditorState.create({ schema, doc: schema.nodes.doc.create(null, nodes), plugins: [history()] });

test("block identity attributes are not copied on split or serialized to HTML", () => {
    const declarations = BlockIdentity.config.addGlobalAttributes();
    const identity = declarations[0].attributes.blockId;
    assert.equal(identity.keepOnSplit, false);
    assert.equal(identity.rendered, false);
    assert.equal(identity.parseHTML(), null);
});

test("split with fresh right identity preserves the original and supports undo/redo", () => {
    let state = stateFor(paragraph(first, "ab"));
    const apply = tr => { state = state.apply(tr); };
    // This is the ProseMirror operation with the extension's declared split
    // policy; the browser's Tiptap command dispatch is tested separately.
    apply(state.tr.split(2, 1, [{ type: schema.nodes.paragraph, attrs: { blockId: null } }]));
    assert.deepEqual(ids(state), [first]);
    assert.equal(state.doc.childCount, 2);
    assert.equal(state.doc.child(1).attrs.blockId, null);
    const saved = assignBlockIDs({ version: 1, content: state.doc.toJSON() }, () => second);
    assert.deepEqual([...blockIDs(saved)], [first, second]);
    checkedContent(saved);
    assert.equal(undo(state, apply), true);
    assert.equal(state.doc.childCount, 1);
    assert.deepEqual(ids(state), [first]);
    assert.equal(redo(state, apply), true);
    assert.equal(state.doc.childCount, 2);
    assert.deepEqual(ids(state), [first]);
});

test("joining adjacent paragraphs keeps the left identity; undo restores both", () => {
    let state = stateFor(paragraph(first, "a"), paragraph(second, "b"));
    const apply = tr => { state = state.apply(tr); };
    apply(state.tr.join(state.doc.firstChild.nodeSize));
    assert.deepEqual(ids(state), [first]);
    assert.equal(state.doc.textContent, "ab");
    assert.equal(undo(state, apply), true);
    assert.deepEqual(ids(state), [first, second]);
    assert.equal(redo(state, apply), true);
    assert.deepEqual(ids(state), [first]);
});

test("a draft copy without HTML identity receives a new ID at save", () => {
    const state = stateFor(paragraph(first, "original"), paragraph(null, "copy"));
    const copied = assignBlockIDs({ version: 1, content: state.doc.toJSON() }, () => third);
    assert.deepEqual([...blockIDs(copied)], [first, third]);
    checkedContent(copied);
    assert.throws(() => checkedContent({ version: 1, content: stateFor(paragraph(first, "original"), paragraph(first, "copy")).doc.toJSON() }));
});
