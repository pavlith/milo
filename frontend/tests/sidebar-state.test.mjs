import assert from "node:assert/strict";
import test from "node:test";
import { createSidebarPresentation, subscribeSidebarRefresh, createSidebarScroll, readSidebarState, sidebarStateJSON } from "../../pkgs/view/src/layout/sidebar-state.ts";

test("sidebar state migrates legacy Contacts and Drive state", () => {
    assert.deepEqual(readSidebarState('{"section":"group:1","expanded":true,"scroll":42}', { expanded: ["groups"] }), {
        selected: "group:1",
        expanded: ["groups"],
        scrollTop: 42,
    });
    assert.deepEqual(readSidebarState('{"section":"all","expanded":false,"scroll":-1}', { expanded: ["groups"] }), {
        selected: "all",
        expanded: [],
        scrollTop: 0,
    });
    assert.deepEqual(readSidebarState('{"selected":"root","expanded":["root","root",4],"scroll":13}'), {
        selected: "root",
        expanded: ["root"],
        scrollTop: 13,
    });
});

test("sidebar state round trips with bounded distinct branch IDs", () => {
    const value = sidebarStateJSON({ selected: "x", expanded: ["a", "b", "a", "c"], scrollTop: 25 }, 2);
    assert.deepEqual(readSidebarState(value), { selected: "x", expanded: ["b", "c"], scrollTop: 25 });
    assert.deepEqual(readSidebarState('{"selected":"root","expanded":["root"],"scroll":0}', {}, ["storages"]), {
        selected: "root",
        expanded: ["root", "storages"],
        scrollTop: 0,
    });
    assert.deepEqual(readSidebarState('{"selected":"root","expanded":["root"],"scrollTop":0}', {}, ["storages"]), {
        selected: "root",
        expanded: ["root"],
        scrollTop: 0,
    });
    assert.deepEqual(readSidebarState("invalid", { selected: "all", expanded: ["statuses"] }), {
        selected: "all",
        expanded: ["statuses"],
        scrollTop: 0,
    });
});

test("all sidebars restore scroll once and do not persist pre-render scroll events", () => {
    const sidebar = createSidebarScroll(42);
    const viewport = { scrollTop: 0 };
    assert.equal(sidebar.capture(viewport), undefined);
    sidebar.restore(null);
    assert.equal(sidebar.capture(viewport), undefined);
    sidebar.restore(viewport);
    assert.equal(viewport.scrollTop, 42);
    viewport.scrollTop = 73;
    sidebar.restore(viewport);
    assert.equal(sidebar.capture(viewport), 73);
    viewport.scrollTop = -5;
    assert.equal(sidebar.capture(viewport), 0);
});

test("sidebar state bounds long trees and paginated restoration within the bridge budget", () => {
    const raw = sidebarStateJSON({
        selected: "a".repeat(32),
        expanded: Array.from({ length: 200 }, (_, i) => i.toString(16).padStart(32, "0")),
        scrollTop: 4000,
        pages: Object.fromEntries(Array.from({ length: 30 }, (_, i) => [i.toString(16).padStart(32, "0"), 240])),
    });
    assert.ok(raw.length <= 2048);
    const restored = readSidebarState(raw);
    assert.equal(restored.scrollTop, 4000);
    assert.ok(restored.expanded.length <= 40);
    assert.ok(Object.keys(restored.pages).length <= 12);
    const bad = readSidebarState(
        JSON.stringify({
            expanded: ["x".repeat(500), "ok"],
            pages: { bad: -1, giant: 100000, good: 48 },
            scrollTop: NaN,
        })
    );
    assert.deepEqual(bad.expanded, ["ok"]);
    assert.deepEqual(bad.pages, { good: 48 });
    assert.deepEqual(readSidebarState("x".repeat(2049), { expanded: ["default"] }).expanded, ["default"]);
});

test("trash tray height and disclosure survive bounded sidebar state restoration",()=>{
 const raw=sidebarStateJSON({expanded:["section:pages","section:trash"],scrollTop:42,trayHeight:320});
 const state=readSidebarState(raw);assert.equal(state.trayHeight,320);assert.ok(state.expanded.includes("section:trash"));
 assert.equal(readSidebarState(sidebarStateJSON({expanded:[],scrollTop:0,trayHeight:1000})).trayHeight,480);
 assert.equal(readSidebarState(sidebarStateJSON({expanded:[],scrollTop:0,trayHeight:-1})).trayHeight,96);
});


test("sidebar presentation saves selection and scroll together once the viewport has restored", () => {
    const initial = sidebarStateJSON({ selected: "agenda", expanded: [], scrollTop: 40 });
    const writes = [];
    const sidebar = createSidebarPresentation(initial, (value) => writes.push(readSidebarState(value)));
    const viewport = { scrollTop: 0 };
    sidebar.save({ selected: "agenda", expanded: [] });
    sidebar.capture(viewport);
    assert.equal(writes.length, 0);
    sidebar.restore(viewport);
    assert.equal(viewport.scrollTop, 40);
    sidebar.save({ selected: "all", expanded: [] });
    viewport.scrollTop = 55;
    sidebar.capture(viewport);
    sidebar.capture(viewport);
    assert.deepEqual(writes.map(({ selected, scrollTop }) => [selected, scrollTop]), [["all", 40], ["all", 55]]);
});

test("sidebar binds both refresh sources and returns explicit refresh completion", async () => {
    let explicit;
    let changed;
    let calls = 0;
    let complete;
    const pending = new Promise((resolve) => { complete = resolve; });
    const stop = subscribeSidebarRefresh({
        onRefresh(listener) { explicit = listener; return () => { explicit = undefined; }; },
        onDataChanged(listener) { changed = listener; return () => { changed = undefined; }; },
    }, () => { calls++; return pending; });

    const refresh = explicit();
    changed();
    assert.equal(calls, 2);
    let completed = false;
    void refresh.then(() => { completed = true; });
    await Promise.resolve();
    assert.equal(completed, false);
    complete();
    await refresh;
    assert.equal(completed, true);
    stop();
    assert.equal(explicit, undefined);
    assert.equal(changed, undefined);
});

test("eviction flush refuses uninitialized state and republishes unchanged navigation", () => {
    const initial = sidebarStateJSON({ selected: "all", expanded: ["groups"], scrollTop: 42 });
    const writes = [];
    const sidebar = createSidebarPresentation(initial, (value) => writes.push(value));
    assert.equal(sidebar.flush(), false);
    sidebar.save({ selected: "all", expanded: ["groups"] });
    assert.equal(writes.length, 0);
    assert.equal(sidebar.flush({ scrollTop: 0 }), true);
    assert.equal(writes[0], initial);
    const viewport = { scrollTop: 0 };
    sidebar.restore(viewport);
    viewport.scrollTop = 73;
    assert.equal(sidebar.flush(viewport), true);
    assert.equal(readSidebarState(writes.at(-1)).scrollTop, 73);
    assert.deepEqual(readSidebarState(writes.at(-1)).expanded, ["groups"]);
});

test("eviction flush propagates failed state writes and permits retry", () => {
    let fail = false;
    const writes = [];
    const sidebar = createSidebarPresentation(undefined, (value) => {
        if (fail) throw new Error("write failed");
        writes.push(value);
    });
    sidebar.save({ selected: "all", expanded: [] });
    fail = true;
    assert.throws(() => sidebar.flush(), /write failed/);
    fail = false;
    assert.equal(sidebar.flush(), true);
    assert.equal(writes.length, 2);
});
