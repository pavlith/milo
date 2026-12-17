import assert from "node:assert/strict";
import test from "node:test";
import { readFileSync } from "node:fs";
import { normalizeCellValue, normalizeCellChanges, validCellValue } from "../src/cell-values.ts";

const cases = JSON.parse(readFileSync(new URL("../../testdata/cell-values.json", import.meta.url), "utf8"));
test("collection scalar contract matches Go fixtures", () => {
    for (const [index, item] of cases.entries()) {
        let valid = false;
        try {
            const value = JSON.parse(item.raw);
            const normalized = normalizeCellValue(item.kind, value);
            assert.equal(validCellValue(item.kind, normalized), true);
            assert.equal(Object.is(normalized, -0), false);
            valid = true;
        } catch (error) {
            if (!(error instanceof SyntaxError || error instanceof TypeError)) throw error;
        }
        assert.equal(valid, item.valid, "fixture " + index + " (" + item.kind + ")");
    }
    for (const value of [undefined, NaN, Infinity, -Infinity, new Date(), {}, []]) {
        assert.equal(validCellValue("number", value), false);
    }
});

test("sparse cell changes distinguish clear, zero, false and empty string", () => {
    const ids = ["a", "b", "c"].map(letter => letter.repeat(32));
    const properties = ids.map((id, i) => ({ id, kind: ["number", "checkbox", "text"][i] }));
    const patch = ids.map((propertyId, i) => ({ propertyId, value: [0, false, ""][i] }));
    assert.deepEqual(normalizeCellChanges(properties, patch), patch);
    assert.deepEqual(normalizeCellChanges(properties, [{ propertyId: ids[2], value: null }]), [{ propertyId: ids[2], value: null }]);
    for (const invalid of [[], [patch[0], patch[0]], [{ propertyId: ids[0] }], [{ propertyId: ids[1], value: "false" }],
        [{ propertyId: "d".repeat(32), value: null }]]) {
        assert.throws(() => normalizeCellChanges(properties, invalid), TypeError);
    }
    assert.throws(() => normalizeCellChanges([...properties, properties[0]], patch), TypeError);
});


import { readCollectionPage, readReferencedRecord } from "../src/collection-page.ts";

const collection = {
    id: "a".repeat(32), revision: 3, title: "Test", created: 1, updated: 1,
    properties: [
        { id: "b".repeat(32), name: "Number", kind: "number", position: 0 },
        { id: "c".repeat(32), name: "Done", kind: "checkbox", position: 1 },
        { id: "d".repeat(32), name: "Text", kind: "text", position: 2 },
    ],
};
const record = {
    id: "e".repeat(32), collectionId: collection.id, collectionRevision: 3,
    revision: 1, title: "Row", blockId: "", created: 1, updated: 1,
};
function pageClient() {
    return {
        records: async (ref, search, after) => {
            assert.equal(ref.revision, 3);
            assert.equal(search, "");
            assert.equal(after, "");
            return { items: [record], next: "next-page" };
        },
        cells: async (ref, recordId, cursor) => {
            assert.equal(ref.revision, 3);
            assert.equal(recordId, record.id);
            return cursor === "" ? {
                items: [{ propertyId: collection.properties[0].id, value: 0 }],
                next: collection.properties[0].id,
            } : {
                items: [
                    { propertyId: collection.properties[1].id, value: false },
                    { propertyId: collection.properties[2].id, value: "" },
                ],
                next: "",
            };
        },
        get: async () => collection,
    };
}
test("collection view joins all sparse cell pages without losing falsy values", async () => {
    const page = await readCollectionPage(pageClient(), collection, "", new AbortController().signal);
    assert.deepEqual(page.rows, [{ ...record, values: {
        [collection.properties[0].id]: 0,
        [collection.properties[1].id]: false,
        [collection.properties[2].id]: "",
    } }]);
    assert.equal(page.next, "next-page");
});
test("collection view rejects revision changes and invalid pagination", async () => {
    const signal = new AbortController().signal;
    const changed = { ...pageClient(), get: async () => ({ ...collection, revision: 4 }) };
    await assert.rejects(readCollectionPage(changed, collection, "", signal), /Collection changed/);
    const repeated = { ...pageClient(), cells: async () => ({
        items: [{ propertyId: collection.properties[0].id, value: 0 }],
        next: collection.properties[0].id,
    }) };
    await assert.rejects(readCollectionPage(repeated, collection, "", signal), /Invalid cell page/);
    const invalid = { ...pageClient(), cells: async () => ({
        items: [{ propertyId: collection.properties[0].id, value: "0" }], next: "",
    }) };
    await assert.rejects(readCollectionPage(invalid, collection, "", signal), /Invalid cell page/);
});
test("collection view does not publish an aborted read", async () => {
    const controller = new AbortController();
    controller.abort();
    await assert.rejects(readCollectionPage(pageClient(), collection, "", controller.signal), { name: "AbortError" });
});


import { boardGroups, boardKey } from "../src/collection-layout.ts";
test("collection board preserves distinct typed group keys and stable checkbox columns", () => {
    const field = "a".repeat(32);
    const rows = [false, 0, "", null, "0"].map((value, i) => ({
        id: String(i), title: "Row " + i, values: value === null ? {} : { [field]: value },
    }));
    const keys = rows.map(row => boardKey(row, field));
    assert.equal(new Set(keys).size, rows.length);
    assert.deepEqual(boardGroups(rows, field, []).map(group => group.key), keys);
    assert.deepEqual(boardGroups(rows, "", []).map(group => group.key), ["null"]);
    assert.equal(boardKey(rows[0], ""), "null");
    assert.equal(boardKey(rows[0], "title"), JSON.stringify(rows[0].title));
    const checkbox = [{id: field, kind: "checkbox"}];
    assert.deepEqual(boardGroups([rows[0]], field, checkbox).map(group => group.value), [false, true, null]);
    assert.deepEqual(boardGroups([], field, checkbox).map(group => group.value), [false, true, null]);
});

test("linked record resolves outside the current view and checks ownership and revision", async () => {
    const signal = new AbortController().signal;
    const client = {
        ...pageClient(),
        records: async () => { throw Error("Must not query current page"); },
        record: async id => { assert.equal(id, record.id); return record; },
    };
    const row = await readReferencedRecord(client, collection, record.id, signal);
    assert.deepEqual(row.values, {
        [collection.properties[0].id]: 0,
        [collection.properties[1].id]: false,
        [collection.properties[2].id]: "",
    });
    await assert.rejects(readReferencedRecord({...client, record: async () => null}, collection, record.id, signal), /Record unavailable/);
    await assert.rejects(readReferencedRecord({...client, record: async () => ({...record, collectionId: "other"})}, collection, record.id, signal), /Collection changed/);
    await assert.rejects(readReferencedRecord({...client, get: async () => ({...collection, revision: 4})}, collection, record.id, signal), /Collection changed/);
    const controller = new AbortController();
    controller.abort();
    await assert.rejects(readReferencedRecord(client, collection, record.id, controller.signal), {name: "AbortError"});
});

import { readRecordPageProperties } from "../src/record-page-properties.ts";
test("record page reads properties, relations and rollups from one revision", async () => {
    const relation = {id:"f".repeat(32),name:"Related",targetCollectionId:collection.id,revision:1,cardinality:"many"};
    const client = {
        ...pageClient(), record:async () => record,
        relations:async ref => { assert.equal(ref.revision,3); return [relation]; },
        relationCounts:async (ref,ids) => { assert.equal(ref.revision,3); assert.deepEqual(ids,[record.id]); return [{recordId:record.id,relationId:relation.id,count:2}]; },
        rollups:async (ref,ids) => { assert.equal(ref.revision,3); assert.deepEqual(ids,[record.id]); return {definitions:[],values:[]}; },
    };
    const signal = new AbortController().signal;
    const snapshot = await readRecordPageProperties(client, record.id, signal);
    assert.deepEqual(Object.values(snapshot.row.values),[0,false,""]);
    assert.equal(snapshot.counts[0].count,2);
    assert.equal(snapshot.relations[0].id,relation.id);
    let reads = 0;
    await assert.rejects(readRecordPageProperties({...client,get:async () => ++reads === 3 ? {...collection,revision:4} : collection}, record.id, signal), /Collection changed/);
    await assert.rejects(readRecordPageProperties({...client,record:async () => null},record.id,signal), /Record unavailable/);
    const abort = new AbortController(); abort.abort();
    await assert.rejects(readRecordPageProperties(client,record.id,abort.signal), {name:"AbortError"});
});

import { recordPageAction } from "../src/record-page-navigation.ts";
test("record page placement maps to explicit owned surface actions", () => {
    assert.equal(recordPageAction("full"),"open");
    assert.equal(recordPageAction("beside"),"record-page-beside");
    assert.equal(recordPageAction("center"),"record-page-center");
    assert.throws(() => recordPageAction("other"), /Invalid record page placement/);
});

import { recordPageID, recordPageResource, pageResourceAddress } from "../src/record-page-navigation.ts";
test("record route uses stable identity, not body ID or draft prefix", () => {
    const record = "a".repeat(32), body = "b".repeat(32);
    assert.equal(recordPageID(recordPageResource(record)), record);
    assert.equal(recordPageID(body),undefined);
    assert.equal(recordPageID("new:"+record),undefined);
    assert.equal(recordPageID("record:"+record+"/block"),undefined);
    assert.throws(() => recordPageResource("invalid"), /Invalid record identity/);
    assert.equal(pageResourceAddress("pavlith.document",body,record),"milo://pavlith.document/record/"+record);
    assert.equal(pageResourceAddress("pavlith.document",body),"milo://pavlith.document/document/"+body);
});

import { duplicateRecordTitle } from "../src/record-page-navigation.ts";
test("copy title retains suffix within the UTF-8 title budget", () => {
    assert.equal(duplicateRecordTitle("Record"," (copy)"),"Record (copy)");
    const title = duplicateRecordTitle("😀".repeat(55)," (копия)");
    assert.ok(new TextEncoder().encode(title).length <= 220);
    assert.ok(title.endsWith(" (копия)"));
    assert.ok(!title.includes("\ufffd"));
});
