import assert from "node:assert/strict";
import test from "node:test";
import { composeGraph, maxLocalNodes, maxLocalEdges, maxExpansions } from "../src/lib/modules/knowledge/graph-data.ts";

const ref = id => ({ owner: "example.notes", type: "record", id });
const uri = id => "milo://example.notes/record/" + id;
const graph = (seed, neighbors, edges, revision = "1") => ({
    seed: ref(seed), nodes: [seed,...neighbors].map((id,i)=>({resource:{ref:ref(id),title:id,revision:i===0?revision:"1"},depth:i===0?0:1})),
    edges: edges.map(([a,b,kind="references"])=>({source:ref(a),target:ref(b),kind})),
    truncated:false,incomplete:false,incomingIndexed:true
});
const ids = result => result.graph.nodes.map(node=>node.resource.ref.id).sort();

test("collapse removes unreachable expansions but retains shared neighbors and directed predicates", () => {
    const base=graph("root",["a","b"],[["root","a"],["b","root"]]);
    const a=graph("a",["c"],[["a","c"]]);
    const b=graph("b",["c"],[["c","b","contains"]]);
    const c=graph("c",["d"],[["c","d"]]);
    const expanded=composeGraph(base,new Map([[uri("a"),a],[uri("c"),c],[uri("b"),b]]));
    assert.deepEqual(ids(expanded),["a","b","c","d","root"]);
    const collapsed=composeGraph(base,new Map([[uri("c"),c],[uri("b"),b]]));
    assert.deepEqual(ids(collapsed),["a","b","c","d","root"]);
    assert.equal(collapsed.graph.edges.some(edge=>edge.source.id==="a" && edge.target.id==="c"),false);
    assert.ok(collapsed.graph.edges.some(edge=>edge.source.id==="c" && edge.target.id==="b" && edge.kind==="contains"));
    const pruned=composeGraph(base,new Map([[uri("c"),c]]));
    assert.deepEqual(ids(pruned),["a","b","root"]);
    assert.equal(pruned.expansions.size,0);
});

test("revision conflicts and duplicate edges do not invent relationships", () => {
    const base=graph("root",["a"],[["root","a"]]);
    const duplicate=graph("a",["root"],[["root","a"]]);
    const conflict=graph("a",["b"],[["a","b"]],"2");
    assert.equal(composeGraph(base,new Map([[uri("a"),duplicate]])).graph.edges.length,1);
    const result=composeGraph(base,new Map([[uri("a"),conflict]]));
    assert.equal(result.graph.incomplete,true);
    assert.deepEqual(ids(result),["a","root"]);
});

test("aggregate graph stays bounded and contains no dangling edges", () => {
    const anchors=Array.from({length:maxExpansions+1},(_,i)=>"a"+i);
    const base=graph("root",anchors,anchors.map(id=>["root",id]));
    const branches=new Map(anchors.map(id=>{
        const neighbors=Array.from({length:64},(_,i)=>id+"n"+i);
        return [uri(id),graph(id,neighbors,neighbors.map(n=>[id,n]))];
    }));
    const result=composeGraph(base,branches);
    assert.ok(result.graph.nodes.length<=maxLocalNodes);
    assert.ok(result.graph.edges.length<=maxLocalEdges);
    assert.ok(result.expansions.size<=maxExpansions);
    assert.equal(result.graph.truncated,true);
    const known=new Set(ids(result));
    assert.ok(result.graph.edges.every(edge=>known.has(edge.source.id)&&known.has(edge.target.id)));
});
