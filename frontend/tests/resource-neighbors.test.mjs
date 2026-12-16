import assert from "node:assert/strict";
import test from "node:test";
import { validResourceNeighborQuery, parseResourceNeighborPage } from "../../sdk/typescript/resource.ts";
const a = {owner:"example.notes",type:"block",id:"a"};
const b = {owner:"example.files",type:"entry",id:"b"};
const query = {ref:a,direction:"outgoing",after:0};
const item = {relation:{source:a,target:b,kind:"references"},resource:{ref:b,title:"Live",revision:"1"}};
const page = {ref:a,direction:"outgoing",items:[item],next:8,snapshot:"a".repeat(64),indexed:false,supported:true,incomplete:false};
test("resource neighbor pages bind direction, identities, snapshot and cursor",()=>{
    assert.deepEqual(parseResourceNeighborPage(page,query),page);
    assert.deepEqual(parseResourceNeighborPage({...page,items:[],incomplete:true},query),{...page,items:[],incomplete:true});
    const more = {...query,after:8,snapshot:page.snapshot};
    assert.ok(parseResourceNeighborPage({...page,next:0},more));
    for (const bad of [{...page,next:7},{...page,indexed:true},{...page,items:[item,item]},
        {...page,items:[{...item,resource:{...item.resource,ref:a}}]},
        {...page,items:[{...item,relation:{...item.relation,source:b,target:a}}]},
        {...page,ref:b},{...page,snapshot:"bad"},{...page,supported:false}]) assert.equal(parseResourceNeighborPage(bad,query),undefined);
    assert.equal(parseResourceNeighborPage({...page,next:0,snapshot:"b".repeat(64)},more),undefined);
    for(const bad of [{...query,after:-1},{...query,after:1},{...query,after:8},{...query,direction:"both"},
        {...query,direction:"incoming",snapshot:page.snapshot}]) assert.equal(validResourceNeighborQuery(bad),false);
    const incoming={ref:b,direction:"incoming",after:0};
    const back={...page,ref:b,direction:"incoming",snapshot:"",indexed:true,next:12,items:[{relation:item.relation,resource:{ref:a,title:"Source",revision:""}}]};
    assert.deepEqual(parseResourceNeighborPage(back,incoming),back);
});
