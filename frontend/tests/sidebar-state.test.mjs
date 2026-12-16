import assert from "node:assert/strict";
import test from "node:test";
import { readSidebarState, sidebarStateJSON } from "../../pkgs/view/src/layout/sidebar-state.ts";

test("sidebar state migrates legacy Contacts and Drive state", () => {
    assert.deepEqual(readSidebarState('{"section":"group:1","expanded":true,"scroll":42}', { expanded: ["groups"] }),
        { selected: "group:1", expanded: ["groups"], scrollTop: 42 });
    assert.deepEqual(readSidebarState('{"section":"all","expanded":false,"scroll":-1}', { expanded: ["groups"] }),
        { selected: "all", expanded: [], scrollTop: 0 });
    assert.deepEqual(readSidebarState('{"selected":"root","expanded":["root","root",4],"scroll":13}'),
        { selected: "root", expanded: ["root"], scrollTop: 13 });
});

test("sidebar state round trips with bounded distinct branch IDs", () => {
    const value = sidebarStateJSON({ selected: "x", expanded: ["a","b","a","c"], scrollTop: 25 }, 2);
    assert.deepEqual(readSidebarState(value), { selected: "x", expanded: ["b","c"], scrollTop: 25 });
    assert.deepEqual(readSidebarState('{"selected":"root","expanded":["root"],"scroll":0}', {}, ["storages"]),
        { selected: "root", expanded: ["root","storages"], scrollTop: 0 });
    assert.deepEqual(readSidebarState('{"selected":"root","expanded":["root"],"scrollTop":0}', {}, ["storages"]),
        { selected: "root", expanded: ["root"], scrollTop: 0 });
    assert.deepEqual(readSidebarState("invalid", { selected: "all", expanded: ["statuses"] }),
        { selected: "all", expanded: ["statuses"], scrollTop: 0 });
});
