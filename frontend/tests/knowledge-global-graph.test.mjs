import assert from "node:assert/strict";
import test from "node:test";
import { parseGlobalGraph } from "../src/lib/modules/knowledge/graph-data.ts";
import { defaultGraphFilters, filterGraph } from "../src/lib/modules/knowledge/graph-filters.ts";

const resource = (owner,id) => ({ref:{owner,type:"record",id},title:id,revision:"1"});
const a=resource("example.docs","a"), b=resource("example.tasks","b"), c=resource("example.docs","c");
const edge={source:a.ref,target:b.ref,kind:"references"};
const page={nodes:[a,b,c],edges:[edge],next:"8:16",incomplete:false};

test("global page clusters owners without creating a synthetic root",()=>{
    const result=parseGlobalGraph(page,"");
    assert.equal(result.graph.seed,undefined);
    assert.deepEqual(result.graph.nodes.map(n=>n.depth),[1,2,1]);
    assert.deepEqual(result.graph.edges,[edge]);
    assert.equal(result.next,"8:16");
    const hidden=filterGraph(result.graph,{...defaultGraphFilters(),providers:["example.docs","example.tasks"]},new Map());
    assert.equal(hidden.nodes.length,0);
    assert.equal(hidden.edges.length,0);
});
test("global pages validate endpoints, unique identities, cursor progress and empty pages",()=>{
    for(const bad of [{...page,nodes:[a,a,b]}, {...page,nodes:[a]}, {...page,edges:[edge,edge]}, {...page,next:"-1:-1"}, {...page,next:"bad"}])
        assert.throws(()=>parseGlobalGraph(bad,""));
    assert.throws(()=>parseGlobalGraph(page,page.next));
    assert.deepEqual(parseGlobalGraph({nodes:[],edges:[],next:"",incomplete:false},"").graph.nodes,[]);
});
