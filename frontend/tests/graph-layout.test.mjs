import assert from "node:assert/strict";
import test from "node:test";
import { graphLayout, extendGraphPositions, edgeEndpoints, groupColor, nodeWidth, nodeHeight } from "../../pkgs/view/src/graph/layout.ts";
import { fitViewport, zoomAt, minZoom, maxZoom } from "../../pkgs/view/src/graph/viewport.ts";

test("graph layers have stable positions, no overlap and opaque ids", () => {
    const nodes = [{id:"root",label:"Root",depth:0},{id:"__proto__",label:"B",depth:1},{id:"c",label:"C",depth:1},{id:"d",label:"D",depth:2}];
    const layout = graphLayout(nodes);
    const p = layout.positions;
    assert.ok(p.root.x < p.__proto__.x && p.__proto__.x < p.d.x);
    assert.ok(p.c.y - p.__proto__.y >= nodeHeight);
    assert.ok(p.d.x + nodeWidth <= layout.width);
    assert.deepEqual(graphLayout(nodes), layout);
    assert.equal(Object.keys(graphLayout([...nodes,nodes[0]]).positions).length,4);
    assert.equal(groupColor("example/record"),groupColor("example/record"));
    assert.ok(groupColor("example/record") >= 1 && groupColor("example/record") <= 5);
});

test("edges terminate at node boundaries and keep direction", () => {
    const a = {x:0,y:0}, b = {x:300,y:0};
    const edge = edgeEndpoints(a,b);
    assert.deepEqual(edge.start,{x:nodeWidth,y:nodeHeight/2});
    assert.deepEqual(edge.end,{x:300,y:nodeHeight/2});
    const reverse = edgeEndpoints(b,a);
    assert.deepEqual(reverse.start,edge.end);
    assert.deepEqual(reverse.end,edge.start);
    assert.ok(Number.isFinite(edgeEndpoints(a,a).start.x));
});

test("zoom keeps the cursor fixed and obeys limits", () => {
    const view = {x:20,y:30,scale:1};
    const point = {x:100,y:80};
    const zoomed = zoomAt(view,point,2);
    assert.equal((point.x-zoomed.x)/zoomed.scale,(point.x-view.x)/view.scale);
    assert.equal((point.y-zoomed.y)/zoomed.scale,(point.y-view.y)/view.scale);
    assert.equal(zoomAt(view,point,100).scale,maxZoom);
    assert.equal(zoomAt(view,point,.0001).scale,minZoom);
    const fit = fitViewport(500,300,800,400);
    assert.ok(fit.scale*800 <= 500 && fit.scale*400 <= 300);
});


test("incremental layout retains dragged and existing positions, places new nodes and prunes removed ones", () => {
    const nodes = [{id:"root",label:"Root",depth:0},{id:"b",label:"B",depth:1}];
    const previous = {...graphLayout(nodes).positions, b:{x:240,y:24}, removed:{x:0,y:0}};
    const next = extendGraphPositions([...nodes,{id:"c",label:"C",depth:1}],previous);
    assert.deepEqual(next.root,previous.root);
    assert.deepEqual(next.b,previous.b);
    assert.ok(next.c.y >= next.b.y + nodeHeight || next.b.y >= next.c.y + nodeHeight);
    assert.equal(Object.hasOwn(next,"removed"),false);
    assert.deepEqual(extendGraphPositions(nodes,next).root,next.root);
});
