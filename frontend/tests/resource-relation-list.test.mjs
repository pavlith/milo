import assert from "node:assert/strict";
import test from "node:test";
import { mergeRelationPage, canLoadMore, maxRelationListPages } from "../../pkgs/view/src/resources/relation-pages.ts";
const row = (key, kind = "references") => ({key,address:"milo://example.notes/block/a",title:"A",kind,sourceOwner:"example.notes",resourceType:"example.notes/block"});
const first = {address:"milo://example.tasks/task/b",direction:"incoming",after:0};
const result = (items,next,incomplete=false) => ({items,next,incomplete,indexed:true,supported:true,snapshot:""});
test("relation pagination preserves predicates and merges duplicates across pages",()=>{
    let page = mergeRelationPage(undefined,first,result([row("a")],8,true));
    page = mergeRelationPage(page,{...first,after:8},result([row("a"),row("b","contains")],16));
    assert.deepEqual(page.items.map(x=>x.key),["a","b"]);
    assert.equal(page.incomplete,true);
    assert.ok(canLoadMore(page));
    page=mergeRelationPage(page,{...first,after:16},result([],24));
    assert.ok(canLoadMore(page));
    assert.throws(()=>mergeRelationPage(page,{...first,after:24},result([],24)));
    assert.throws(()=>mergeRelationPage(page,{...first,after:24},result([row("a"),row("a")],32)));
});
test("relation pagination is bounded even when all candidate pages are empty",()=>{
    let page;
    for(let i=0;i<maxRelationListPages;i++) page=mergeRelationPage(page,{...first,after:i*8},result([],(i+1)*8));
    assert.equal(canLoadMore(page),false);
    assert.throws(()=>mergeRelationPage(page,{...first,after:page.next},result([],page.next+8)));
});
test("outgoing continuation cannot combine different snapshots",()=>{
    const q={...first,direction:"outgoing"};
    const p={...result([row("a")],8),indexed:false,snapshot:"one"};
    const page=mergeRelationPage(undefined,q,p);
    assert.throws(()=>mergeRelationPage(page,{...q,after:8,snapshot:"one"},{...p,next:0,snapshot:"two"}));
    assert.equal(mergeRelationPage(page,{...q,after:8,snapshot:"one"},{...p,next:0}).next,0);
});
