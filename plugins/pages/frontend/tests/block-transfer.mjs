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

test("missing source identities cannot create an undo receipt", () => {
    assert.throws(() => blockMoveUndo(source, destination, "missing", body(block("other"))));
    assert.deepEqual(blockMoveUndo(source, destination, "nested", body({ type: "callout", content: [block("nested")] })).placement, { index: 0, replaceEmpty: true, path: [0] });
});

test("nested receipts retain the parent path and list prefixes need a placeholder", () => {
    const document = body({type:"columnLayout",content:[{type:"column",content:[block("before"),block("moved")]}]});
    const receipt = blockMoveUndo(source,destination,"moved",document);
    assert.deepEqual(receipt.placement,{index:1,replaceEmpty:false,path:[0,0]});
    document.content.content[0].content.reverse();
    assert.deepEqual(receipt.placement.path,[0,0]);
    for (const type of ["listItem","taskItem"]) {
        assert.deepEqual(blockMoveUndo(source,destination,"moved",body({type:"bulletList",content:[{type,content:[block("moved"),block("after")]}]})).placement,
            {index:0,replaceEmpty:true,path:[0,0]});
    }
});

test("undo produces a redo receipt with live positions and monotonic revisions", async () => {
    const {reverseBlockMove}=await import("../src/block-transfer.ts");
    const undo=blockMoveUndo(source,destination,"moved",body({type:"callout",content:[block("moved")]}));
    const calls=[];
    const redo=await reverseBlockMove(undo,{
        read:async(id)=>({id,revision:undo.source.revision,content:body(block("existing"),block("moved"))}),
        moveBlock:async(...args)=>{calls.push(args);},
    },new AbortController().signal);
    assert.deepEqual(calls,[[undo.source,undo.destination,undo.blockId,undo.placement]]);
    assert.deepEqual(redo,{source:{id:source.id,revision:10},destination:{id:destination.id,revision:10},blockId:"moved",placement:{index:1,replaceEmpty:false}});
});

test("changed, missing, foreign or cancelled donors never dispatch a reversal", async () => {
    const {reverseBlockMove}=await import("../src/block-transfer.ts");
    const undo=blockMoveUndo(source,destination,"moved",body(block("moved")));
    for (const donor of [null,{id:undo.source.id,revision:10,content:body(block("moved"))},{id:"foreign",revision:9,content:body(block("moved"))}]) {
        await assert.rejects(reverseBlockMove(undo,{read:async()=>donor,moveBlock:async()=>assert.fail("unexpected mutation")},new AbortController().signal));
    }
    const scope=new AbortController();
    await assert.rejects(reverseBlockMove(undo,{read:async()=>{scope.abort();return {id:undo.source.id,revision:9,content:body(block("moved"))};},moveBlock:async()=>assert.fail("cancelled mutation")},scope.signal));
});

test("failed reversal does not return a replacement receipt", async () => {
    const {reverseBlockMove}=await import("../src/block-transfer.ts");
    const undo=blockMoveUndo(source,destination,"moved",body(block("moved")));
    const snapshot=structuredClone(undo);
    await assert.rejects(reverseBlockMove(undo,{read:async()=>({id:undo.source.id,revision:9,content:body(block("moved"))}),moveBlock:async()=>{throw Error("conflict");}},new AbortController().signal),/conflict/);
    assert.deepEqual(undo,snapshot);
});
