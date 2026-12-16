import assert from "node:assert/strict";
import test from "node:test";
import { defaultGraphFilters, filterGraph, graphFilterOptions, toggleGraphFilter, pruneGraphFilters } from "../src/lib/modules/knowledge/graph-filters.ts";
const ref = (owner,type,id) => ({owner,type,id});
const seed = ref("example.docs","document","root"), a=ref("example.docs","record","a"), b=ref("example.tasks","record","b"), c=ref("example.tasks","task","c");
const uri = r => "milo://"+r.owner+"/"+r.type+"/"+r.id;
const graph = {seed,nodes:[seed,a,b,c].map((r,i)=>({resource:{ref:r,title:r.id,revision:"1"},depth:i===0?0:1})),
    edges:[{source:seed,target:a,kind:"references"},{source:b,target:seed,kind:"references"},{source:b,target:c,kind:"depends-on"}],
    truncated:true,incomplete:false,incomingIndexed:true};
const ids = result => result.nodes.map(n=>n.resource.ref.id);
const live = new Map([[uri(a),{status:"missing"}]]);
test("facets are owner-qualified and built from the full loaded graph",()=>{
    const options=graphFilterOptions(graph,new Map([["example.docs/record",{title:{en:"Record",ru:"Запись"}}]]),new Map([["example.docs",{en:"Docs",ru:"Документы"}]]),"ru");
    assert.equal(options.providers.length,2);
    assert.equal(options.types.length,4);
    assert.equal(options.relations.length,3);
    assert.equal(options.types.find(x=>x.id==="example.docs/record").label,"Запись · Документы");
    assert.equal(options.providers.find(x=>x.id==="example.docs").count,2);
});
test("filtering keeps the seed and never fabricates edges or mutates the snapshot",()=>{
    let f=toggleGraphFilter(defaultGraphFilters(),"providers","example.docs");
    let result=filterGraph(graph,f,live);
    assert.deepEqual(ids(result),["root","b","c"]);
    assert.equal(result.edges.length,2);
    f=toggleGraphFilter(f,"relations","example.tasks/references");
    result=filterGraph(graph,f,live);
    assert.equal(result.edges.length,1);
    assert.equal(result.edges[0].kind,"depends-on");
    assert.equal(result.truncated,true);
    assert.equal(graph.nodes.length,4);
    assert.equal(graph.edges.length,3);
});
test("isolated and unavailable filters respect pending state and source identity",()=>{
    const f={...defaultGraphFilters(),hideUnavailable:true,hideIsolated:true,relations:["example.tasks/depends-on"]};
    assert.deepEqual(ids(filterGraph(graph,f,live)),["root","b"]);
    assert.deepEqual(ids(filterGraph(graph,{...f,hideIsolated:false},live)),["root","b","c"]);
    assert.deepEqual(ids(filterGraph(graph,{...f,providers:["example.tasks","example.docs"]},live)),["root"]);
});
test("obsolete exclusions are pruned and new facets remain enabled",()=>{
    const f={...defaultGraphFilters(),types:["example.docs/record","old/type"],highlightSelected:true};
    const result=pruneGraphFilters(f,graphFilterOptions(graph,new Map(),new Map(),"en"));
    assert.deepEqual(result.types,["example.docs/record"]);
    assert.equal(result.highlightSelected,true);
    assert.deepEqual(toggleGraphFilter(result,"types","example.docs/record").types,[]);
});

test("relation facets use source-owned exact and family presentation without merging predicates",()=>{
    const relations=new Map([["example.tasks/references",{title:{en:"Links",ru:"Ссылается"},inverseTitle:{en:"Linked by"}}],["example.tasks/depends",{family:true,title:{en:"Dependency",ru:"Зависимость"},inverseTitle:{en:"Required by"}}]]);
    const options=graphFilterOptions(graph,new Map(),new Map(),"ru",new Map(),relations);
    assert.equal(options.relations.find(x=>x.id==="example.tasks/references").label,"Ссылается (references) · example.tasks");
    assert.equal(options.relations.find(x=>x.id==="example.docs/references").label,"references · example.docs");
    assert.equal(options.relations.find(x=>x.id==="example.tasks/depends-on").label,"Зависимость (depends-on) · example.tasks");
});
