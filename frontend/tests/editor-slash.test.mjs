import assert from "node:assert/strict";
import test from "node:test";
import { matchSlash, filterSlash, moveSlash, slashCommands, executeSlash, executeSlashReference, insertCollectionAtParagraph, transferredFiles, hasExternalFiles, transferredFileKind } from "@milo-platform/editor/slash-commands";

const state = (text, { empty = true, depth = 1, type = "paragraph", parentType = "listItem", offset = text.length } = {}) => ({
    selection: { empty, $from: {
        depth, parentOffset: offset, pos: 1 + offset, start: () => 1,
        node: relativeDepth => { assert.equal(relativeDepth, -1); return { type: { name: parentType } }; },
        parent: { type: { name: type }, content: { size: text.length }, textBetween: () => text },
    } },
});
const labels = Object.fromEntries(slashCommands.map(item => [item.id, item.id]));
test("slash menu matches complete queries in supported paragraph containers", () => {
    assert.deepEqual(matchSlash(state("/")), { from: 1, to: 2, query: "", key: "1:2:/" });
    assert.equal(matchSlash(state("/заголовок")).query, "заголовок");
    for (const text of ["abc /", "/a/b", "/\n", "/\uFFFC", "/" + "x".repeat(49)]) assert.equal(matchSlash(state(text)), undefined);
    for (const options of [{ empty: false }, { depth: 2 }, { type: "codeBlock" }, { offset: 1 }]) assert.equal(matchSlash(state("/text", options)), undefined);
    for (const parentType of ["column", "callout", "detailsContent"]) {
        assert.equal(matchSlash(state("/text", { depth: 3, parentType })).query, "text");
    }
    for (const parentType of ["blockquote", "tableCell", "taskItem"]) {
        assert.equal(matchSlash(state("/text", { depth: 3, parentType })), undefined);
    }
});
test("slash search filters English aliases and localized labels", () => {
    assert.deepEqual(filterSlash("h2", labels), ["heading2"]);
    assert.deepEqual(filterSlash("number list", labels), ["ordered"]);
    assert.deepEqual(filterSlash("таб", { ...labels, table: "Таблица" }), ["table"]);
    assert.equal(filterSlash("", labels).length, slashCommands.length);
    assert.deepEqual(filterSlash("no such command", labels), []);
    assert.equal(moveSlash(0, -1, 3), 2);
    assert.equal(moveSlash(2, 1, 3), 0);
    assert.equal(moveSlash(1, 1, 0), 0);
});
test("slash execution rejects stale matches, read-only state and invalid reference input before changing anything", () => {
    const match = matchSlash(state("/"));
    const editor = { isEditable: true, state: state("/code") };
    assert.equal(executeSlash(editor, match, "code"), false);
    assert.equal(executeSlash({ isEditable: false, state: state("/") }, match, "code"), false);
    assert.equal(executeSlashReference({ isEditable: true, state: state("/") }, match, "https://example.test", "x"), false);
});

test("collection slash discovery and early rejection", () => {
    assert.deepEqual(filterSlash("collection", labels), ["collection"]);
    assert.deepEqual(filterSlash("коллекция", {...labels, collection:"Коллекция"}), ["collection"]);
    const match = matchSlash(state("/collection"));
    assert.equal(insertCollectionAtParagraph({isEditable:true,state:state("/other")}, "a".repeat(32), null, match), false);
    assert.equal(insertCollectionAtParagraph({isEditable:false,state:state("/collection")}, "a".repeat(32), null, match), false);
    assert.equal(insertCollectionAtParagraph({isEditable:true,state:state("/collection")}, "bad", null, match), false);
});

test("external file transfer never intercepts Milo blocks or plain text", () => {
    const png = new File(["image"], "Image.png", {type:"image/png"});
    const transfer = {types:["Files"], files:[png], items:[]};
    assert.equal(hasExternalFiles(transfer), true);
    assert.deepEqual(transferredFiles(transfer), [png]);
    for (const type of ["application/x-milo-editor-blocks", "application/x-milo-editor-blocks+json"]) {
        assert.equal(hasExternalFiles({...transfer, types:["Files",type]}), false);
        assert.deepEqual(transferredFiles({...transfer, types:["Files",type]}), []);
    }
    assert.deepEqual(transferredFiles({types:["text/plain"], files:[],items:[]}), []);
    assert.deepEqual(transferredFiles({types:["Files"], files:[],items:[{kind:"file",getAsFile:()=>png}]}), [png]);
    assert.equal(transferredFileKind(png), "image");
    assert.equal(transferredFileKind({type:"image/svg+xml"}), "file");
    assert.equal(transferredFileKind({type:"application/pdf"}), "file");
});
