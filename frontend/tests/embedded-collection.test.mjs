import assert from "node:assert/strict";
import test from "node:test";
import { readEmbeddedCollection } from "../../plugins/document/frontend/src/embedded-collection.ts";

const id = "a".repeat(32), viewId = "b".repeat(32), recordId = "c".repeat(32), prop = "d".repeat(32);
const collection = { id, revision: 1, title: "Projects", properties: [{id:prop,name:"Hours",kind:"number",position:0}] };
const config = {version:1,layout:"board",query:{sort:[],group:"",filter:{field:prop,operator:"gt",value:5}},columns:[],hidden:[prop]};
function fixture() {
    const calls = [];
    const client = {
        get: async () => collection,
        getView: async () => ({id:viewId,valid:true,config}),
        records: async () => { calls.push("records"); return {items:[],next:""}; },
        viewRecords: async (_collection, query) => { calls.push(query); return {items:[{id:recordId,collectionId:id,collectionRevision:1,title:"Milo"}],next:""}; },
        cells: async () => ({items:[{propertyId:prop,value:8}],next:""}),
        relations: async () => [],
        relationCounts: async () => [],
        rollups: async () => ({definitions:[],values:[]}),
    };
    return { client, calls };
}

test("embed preserves saved view filters and hidden columns", async () => {
    const {client,calls} = fixture();
    const result = await readEmbeddedCollection(client,id,viewId,new AbortController().signal);
    assert.equal(result.status,"ready");
    assert.deepEqual(calls,[config.query]);
    assert.deepEqual(result.properties,[]);
    assert.equal(result.page.rows[0].values[prop],8);
});
test("missing and invalid saved views never fall back to unfiltered records", async () => {
    for (const saved of [null,{id:viewId,valid:false,config},{id:prop,valid:true,config}]) {
        const {client,calls} = fixture();
        client.getView = async () => saved;
        const result = await readEmbeddedCollection(client,id,viewId,new AbortController().signal);
        assert.equal(result.status,"viewMissing");
        assert.deepEqual(calls,[]);
    }
});
test("default preview uses the collection and handles missing targets", async () => {
    const {client,calls} = fixture();
    const signal = new AbortController().signal;
    assert.equal((await readEmbeddedCollection(client,id,null,signal)).status,"ready");
    assert.deepEqual(calls,["records"]);
    client.get = async () => null;
    assert.equal((await readEmbeddedCollection(client,id,null,signal)).status,"missing");
});
test("aborted or changed collection snapshots never reach the renderer", async () => {
    const {client} = fixture();
    const controller = new AbortController();
    controller.abort();
    await assert.rejects(readEmbeddedCollection(client,id,viewId,controller.signal),{name:"AbortError"});
    let reads = 0;
    client.get = async () => ++reads === 3 ? {...collection,revision:2} : collection;
    await assert.rejects(readEmbeddedCollection(client,id,viewId,new AbortController().signal),/Collection changed/);
});
