import assert from "node:assert/strict";
import test from "node:test";
import { SearchRegistry } from "@milo-platform/workbench/search/registry";
test("scope-only graph search never runs in all sources",async()=>{
 const searches=new SearchRegistry();
 let calls=0;
 const provider={id:"test.graph",owner:"test",label:"Graph",scope:"graph",scopeOnly:true,limit:2,timeoutMS:1000,query:()=>{calls++;return []}};
 searches.register(provider);
 const providers=[searches.lookup(provider.id)];
 const session=searches.session(()=>{});
 session.query("project",providers);
 await new Promise(resolve=>setTimeout(resolve,0));
 assert.equal(calls,0);
 session.query("project",providers,"graph");
 await new Promise(resolve=>setTimeout(resolve,0));
 assert.equal(calls,1);
 session.cancel();
});
