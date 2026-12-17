import assert from "node:assert/strict";
import test from "node:test";
import { pageActions } from "../src/page-actions.ts";

test("failed editor opening retries the same committed creation without duplicate pages", async () => {
    let creates = 0,
        opens = 0,
        changed = 0;
    const ids = [];
    const api = pageActions(
        {
            pageHeader: async () => null,
            createTreeEntry: async (_kind, parent, _title, id) => {
                assert.equal(parent, "parent");
                ids.push(id);
                creates++;
            },
            open: async (id) => {
                ids.push(id);
                if (++opens === 1) throw Error("open failure");
            },
        },
        () => changed++
    );
    await assert.rejects(api.create("parent", "Untitled"));
    const created = await api.create("parent", "Untitled");
    assert.equal(creates, 1);
    assert.equal(opens, 2);
    assert.equal(changed, 1);
    assert.equal(new Set(ids).size, 1);
    assert.equal(created, ids[0]);
});
test("repeated clicks cannot dispatch parallel creations", async () => {
    let resolve;
    const waiting = new Promise((r) => (resolve = r));
    let creates = 0;
    const api = pageActions(
        {
            pageHeader: async () => null,
            createTreeEntry: async () => {
                creates++;
                await waiting;
            },
            open: async () => {},
        },
        () => {}
    );
    const first = api.create("", "New");
    await Promise.resolve();
    assert.equal(await api.create("", "New"), undefined);
    resolve();
    await first;
    assert.equal(creates, 1);
});
test("rename uses content revision for pages and tree revision for folders", async () => {
    const seen = [];
    const api = pageActions(
        {
            renamePage: async (ref, title) => seen.push(["page", ref, title]),
            renameFolder: async (ref, title) => seen.push(["folder", ref, title]),
        },
        () => {}
    );
    const entry = { id: "x", revision: 8, documentRevision: 3, kind: "page" };
    await api.rename(entry, "Title");
    await api.rename({ ...entry, kind: "folder" }, "Folder");
    assert.deepEqual(seen[0], ["page", { id: "x", revision: 3 }, "Title"]);
    assert.equal(seen[1][1].revision, 8);
});

test("sidebar mutation client blocks dirty pages and honours cancelled resource close", async () => {
    const { documentClient } = await import("../src/client.ts");
    const seen = [];
    let dirty = true,
        closed = false;
    const client = documentClient({
        query: async () => null,
        invoke: async (ref) => {
            seen.push(ref);
            return true;
        },
        resourceStatus: async () => ({ open: true, dirty }),
        closeResource: async () => closed,
    });
    const id = "a".repeat(32),
        ref = { id, revision: 1 };
    await assert.rejects(client.renamePage(ref, "Changed"));
    await assert.rejects(client.trashEntry({ ...ref, kind: "page" }));
    await assert.rejects(client.duplicatePage(ref, "Copy"));
    assert.equal(seen.length, 0);
    dirty = false;
    await assert.rejects(client.trashEntry({ ...ref, kind: "page" }));
    assert.equal(seen.length, 0);
    closed = true;
    await client.trashEntry({ ...ref, kind: "page" });
    assert.equal(seen.length, 1);
    assert.equal(seen[0].id, "pavlith.document.trash-entry");
});

test("editor creation and duplication release busy close protection before opening",async()=>{
 const events=[];let opens=0,copies=0;
 const api=pageActions({duplicatePage:async(_ref,_title,cleanEditor)=>{assert.equal(cleanEditor,true);events.push("commit");copies++;return "copy";},open:async()=>{events.push("open");if(++opens===1)throw Error("open failure");}},()=>events.push("changed"),()=>events.push("clean"));
 const entry={id:"source",documentRevision:3,title:"Page"};
 await assert.rejects(api.duplicate(entry,"copy",true));await api.duplicate(entry,"copy",true);
 assert.equal(copies,1);assert.deepEqual(events,["commit","changed","clean","open","clean","open"]);
});
