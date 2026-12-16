import { visibleProperties } from "../../plugins/document/frontend/src/collection-layout.ts";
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

test("embedded snapshots preserve saved layout and grouping for shared renderer", async () => {
    const {client} = fixture();
    const result = await readEmbeddedCollection(client,id,viewId,new AbortController().signal);
    assert.equal(result.status,"ready");
    assert.equal(result.config.layout,"board");
    assert.equal(result.config.query.group,config.query.group);
});

test("shared column projection respects order, hidden and removed properties", () => {
    const properties = [
        {id:"a",name:"A",kind:"text",position:0},
        {id:"b",name:"B",kind:"number",position:1},
        {id:"c",name:"C",kind:"checkbox",position:2},
    ];
    assert.deepEqual(visibleProperties(properties,{columns:["removed","c","c"],hidden:["b"]}).map(p=>p.id),["c","a"]);
    assert.deepEqual(visibleProperties(properties,{columns:[],hidden:[]}),properties);
});

test("embedded cursor is used only for the matching collection and saved view revision", async () => {
    const {client} = fixture();
    const cursors = [];
    client.getView = async () => ({id:viewId,revision:7,valid:true,config});
    client.viewRecords = async (_collection, _query, after) => { cursors.push(after); return {items:[],next:""}; };
    const signal = new AbortController().signal;
    const valid = await readEmbeddedCollection(client,id,viewId,signal,{after:"cursor",revision:1,viewRevision:7});
    assert.equal(valid.after,"cursor");
    const stale = await readEmbeddedCollection(client,id,viewId,signal,{after:"cursor",revision:1,viewRevision:6});
    assert.equal(stale.after,"");
    assert.deepEqual(cursors,["cursor",""]);
});
