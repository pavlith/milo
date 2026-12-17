import assert from "node:assert/strict";
import test from "node:test";
import { blockMoveUndo } from "../src/block-transfer.ts";

const source = { id: "source", revision: 8 }, destination = { id: "destination", revision: 2 };
const block = id => ({ type: "paragraph", attrs: { blockId: id } });
const body = (...content) => ({ version: 1, content: { type: "doc", content } });

test("move undo pins both post-commit revisions and the original sibling position", () => {
    assert.deepEqual(blockMoveUndo(source, destination, "moved", body(block("before"), block("moved"), block("after"))), {
        source: { id: destination.id, revision: 9 }, destination: { id: source.id, revision: 9 },
        blockId: "moved", placement: { index: 1, replaceEmpty: false },
    });
    assert.equal(blockMoveUndo(destination, source, "moved", body(block("moved"))).destination.revision, 3);
});

test("sole-block undo replaces only the generated empty paragraph, without retaining a body snapshot", () => {
    const document = body(block("moved"));
    const undo = blockMoveUndo(source, destination, "moved", document);
    document.content.content[0].attrs.blockId = "later edit";
    assert.deepEqual(undo.placement, { index: 0, replaceEmpty: true });
    assert.equal(undo.blockId, "moved");
    assert.equal(Object.hasOwn(undo, "content"), false);
});

test("missing or nested source identities cannot create an undo receipt", () => {
    assert.throws(() => blockMoveUndo(source, destination, "missing", body(block("other"))));
    assert.throws(() => blockMoveUndo(source, destination, "nested", body({ type: "callout", content: [block("nested")] })));
});
