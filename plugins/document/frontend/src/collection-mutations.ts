import type { Collection, CollectionClient, CollectionProperty, CollectionRelation, RecordWrite, CellValue } from "./collections";
import type { CollectionRow } from "./collection-page";
import { cellInputValue, normalizeCellValue } from "./cell-values.ts";

export type RecordMutation =
    | { mode: "record"; record: RecordWrite }
    | { mode: "cell"; row: CollectionRow; property: CollectionProperty; value: string }
    | { mode: "links"; row: CollectionRow; relation: CollectionRelation; targetIds: string[] }
    | { mode: "delete"; row: CollectionRow };

export function recordCellValue(property: CollectionProperty, input: string, clear = false): CellValue {
    return normalizeCellValue(property.kind, clear ? null : cellInputValue(property.kind, input));
}

// Existing backend CAS covers the collection revision and individual record.
// A draft is never replayed automatically against a fresher revision.
export async function applyRecordMutation(client: CollectionClient, collection: Collection, draft: RecordMutation, clear = false) {
    switch (draft.mode) {
        case "record": return client.saveRecord(collection, { ...draft.record, title: draft.record.title.trim() });
        case "cell": return client.saveRecord(collection, draft.row, [{propertyId:draft.property.id,value:recordCellValue(draft.property,draft.value,clear)}]);
        case "links": return client.saveRelationLinks(collection,draft.row,draft.relation.id,[...draft.targetIds]);
        case "delete": return client.removeRecord(collection,draft.row);
    }
}
