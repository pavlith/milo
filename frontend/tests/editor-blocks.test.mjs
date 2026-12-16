import assert from "node:assert/strict";
import test from "node:test";
import { assignBlockIDs, blockIDs } from "../../pkgs/editor/src/blocks.ts";

const first = "a".repeat(32), second = "b".repeat(32);
const doc = (...content) => ({ version: 1, content: { type: "doc", content } });
test("explicit allocation preserves stored identity and traverses nested text blocks", () => {
    const original = doc(
        { type: "heading", attrs: { level: 2, blockId: first } },
        { type: "bulletList", content: [{ type: "listItem", content: [{ type: "paragraph" }] }] },
    );
    let calls = 0;
    const saved = assignBlockIDs(original, () => { calls++; return second; });
    assert.equal(calls, 1);
    assert.deepEqual([...blockIDs(saved)], [first, second]);
    assert.equal(original.content.content[1].content[0].content[0].attrs, undefined);
    assert.deepEqual(assignBlockIDs(saved, () => { throw Error("unexpected allocation"); }), saved);
});

test("explicit allocation rejects collisions and invalid stored identities", () => {
    assert.throws(() => assignBlockIDs(doc(
        { type: "paragraph" },
        { type: "heading", attrs: { blockId: first } },
    ), () => first));
    assert.throws(() => blockIDs(doc(
        { type: "paragraph", attrs: { blockId: first } },
        { type: "codeBlock", attrs: { blockId: first } },
    )));
    assert.throws(() => blockIDs(doc({ type: "table", attrs: { blockId: first } })));
    assert.throws(() => assignBlockIDs(doc({ type: "paragraph" }), () => "bad"));
});

test("each embed receives its own identity in the shared block namespace", () => {
    const embed = {type:"collectionEmbed",attrs:{collectionId:first,viewId:null}};
    const ids = [first,second];
    const saved = assignBlockIDs(doc(embed,embed), () => ids.shift());
    assert.deepEqual([...blockIDs(saved)],[first,second]);
    assert.equal(saved.content.content[1].attrs.collectionId,first);
    assert.throws(() => blockIDs(doc(
        {type:"paragraph",attrs:{blockId:first}},
        {...embed,attrs:{...embed.attrs,blockId:first}},
    )));
});
