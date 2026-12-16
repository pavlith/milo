import assert from "node:assert/strict";
import test from "node:test";
import { applyRecordMutation, recordCellValue } from "../../plugins/document/frontend/src/collection-mutations.ts";
const collection = { id:"a".repeat(32), revision:7 };
const row = { id:"b".repeat(32), revision:4, title:"Milo", blockId:"c".repeat(32) };
const property = { id:"d".repeat(32),kind:"number" };
test("cell mutation preserves both CAS tokens and existing binding", async () => {
    const calls = [];
    const client = {saveRecord:async (...args) => {calls.push(args);}};
    await applyRecordMutation(client,collection,{mode:"cell",row,property,value:"12.5"});
    assert.deepEqual(calls,[[collection,row,[{propertyId:property.id,value:12.5}]]]);
    await applyRecordMutation(client,collection,{mode:"cell",row,property,value:"invalid"},true);
    assert.deepEqual(calls[1][2],[{propertyId:property.id,value:null}]);
    assert.throws(() => recordCellValue(property,"NaN"));
});
test("mutation conflicts are not retried automatically", async () => {
    let calls = 0;
    const client = {saveRecord:async () => {calls++;throw Error("Conflict");}};
    await assert.rejects(applyRecordMutation(client,collection,{mode:"record",record:row}),/Conflict/);
    assert.equal(calls,1);
});
test("relation and delete operations retain record revisions", async () => {
    const calls = [];
    const client = {saveRelationLinks:async (...args) => calls.push(args),removeRecord:async (...args) => calls.push(args)};
    await applyRecordMutation(client,collection,{mode:"links",row,relation:{id:"relation"},targetIds:["target"]});
    await applyRecordMutation(client,collection,{mode:"delete",row});
    assert.deepEqual(calls,[[collection,row,"relation",["target"]],[collection,row]]);
});
