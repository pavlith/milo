import assert from "node:assert/strict";
import test from "node:test";
import { parseKnowledgeSearch, knowledgeSearchItems } from "../src/lib/modules/knowledge/search-data.ts";
const a={owner:"example.notes",type:"document",id:"a"},b={owner:"example.tasks",type:"task",id:"b"};
const seed={resource:{ref:a,title:"Project",revision:"1"},match:"title"};
const linked={resource:{ref:b,title:"Task",revision:"1"},match:"relation",via:{seed:a,edge:{source:b,target:a,kind:"references"}}};
const result={items:[seed,linked],incomplete:false,truncated:false};
test("graph search retains directed provenance and labels related hits",()=>{
 const parsed=parseKnowledgeSearch(result,25);
 const items=knowledgeSearchItems(parsed,"milo.knowledge.open-graph");
 assert.match(items[1].description,/Related resource · Project ← references/);
 assert.equal(items[1].resource,"milo://example.tasks/task/b");
});
test("graph search rejects unanchored, disconnected and content-bearing related hits",()=>{
 for(const items of [[linked],[linked,seed],[seed,{...linked,snippet:"private"}],[seed,{...linked,via:{...linked.via,edge:{source:b,target:{...a,id:"other"},kind:"references"}}}]])
  assert.throws(()=>parseKnowledgeSearch({...result,items},25));
});
