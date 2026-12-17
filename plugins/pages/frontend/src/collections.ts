import { ownedClient, resourceID, type OwnedTransport } from "@milo-platform/plugin-ui/workspace";
import { templateClient } from "./templates";
import { owner, type Ref, type Summary } from "./client";

import { normalizeCellChanges, type PropertyKind, type CellChange, type CellValue } from "./cell-values";
export { propertyKinds, validCellValue, normalizeCellValue, normalizeCellChanges } from "./cell-values";
export type { PropertyKind, CellValue, CellChange } from "./cell-values";
export type CollectionProperty = { id: string; name: string; kind: PropertyKind; position: number };
export type Collection = Summary & { properties: CollectionProperty[] };
export type CollectionPage = { items: Summary[]; next: string };
export type CollectionRecord = Summary & { collectionId: string; collectionRevision: number; blockId: string };
export type ViewOperator = "eq" | "neq" | "lt" | "gt" | "contains" | "empty" | "not-empty";
export type ViewSort = { field: string; direction: "ascending" | "descending" };
export type RecordView = { filter?: { field: string; operator: ViewOperator; value: CellValue }; sort: ViewSort[]; group: string };
export const collectionLayouts = ["table", "board", "list", "grid"] as const;
export type CollectionLayout = typeof collectionLayouts[number];
export type CollectionViewConfig = { version: 1; layout: CollectionLayout; query: RecordView; columns: string[]; hidden: string[] };
export type SavedView = Summary & { config: CollectionViewConfig; valid: boolean };
export type CollectionRelation = Ref & { name: string; targetCollectionId: string; cardinality: "one" | "many" };
export type RelationCount = { recordId: string; relationId: string; count: number };
export type RecordBacklink = { relationId: string; relationName: string; recordId: string; recordTitle: string; collectionId: string; collectionTitle: string };
export type BacklinkPage = { items: RecordBacklink[]; next: string };
export type EmbedLocation = { blockId: string; documentId: string; documentTitle: string; documentRevision: number; position: number; viewId: string; viewTitle: string };
export type EmbedLocationPage = { items: EmbedLocation[]; next: string };
export const rollupOperations = ["count","sum","avg","min","max","count_true","percent_true","count_unique"] as const;
export type RollupOperation = typeof rollupOperations[number];
export type Rollup = Ref & { name: string; relationId: string; propertyId: string; operation: RollupOperation };
export type RollupDefinition = Rollup & { valid: boolean };
export type RollupValue = { recordId: string; rollupId: string; value: number | null };
export type RollupPage = { definitions: RollupDefinition[]; values: RollupValue[] };
export type RecordPage = { items: CollectionRecord[]; next: string };
export type CellPage = { items: CellChange[]; next: string };
export type RecordWrite = { id: string; revision: number; title: string; blockId: string; templateId?:string;templateRevision?:number;changes?:CellChange[] };

// Shared owner-scoped collection transport.
export function collectionClient(transport: OwnedTransport) {
    const { query, mutate, open } = ownedClient(owner, transport);
    return {
        templates:templateClient(transport),
        open: (id: string) => open("collection-open", id),
        list: (search = "", after = "", signal?: AbortSignal) =>
            query<CollectionPage>("collection-list", { search, after }, signal),
        get: (id: string, signal?: AbortSignal) => query<Collection | null>("collection-get", { id }, signal),
        save: ({ id, revision }: Ref, title: string) => mutate("collection-save", { id, revision, title }),
        remove: ({ id, revision }: Ref) => mutate("collection-delete", { id, revision }),
        saveProperty: ({ id, revision }: Ref, property: { id: string; name: string; kind: PropertyKind }, create: boolean) =>
            mutate("property-save", { id, revision, propertyId: property.id, name: property.name, kind: property.kind, create }),
        removeProperty: ({ id, revision }: Ref, propertyId: string) =>
            mutate("property-delete", { id, revision, propertyId }),
        records: ({ id, revision }: Ref, search = "", after = "", signal?: AbortSignal) =>
            query<RecordPage>("record-list", { id, revision, search, after }, signal),
        viewRecords: ({ id, revision }: Ref, view: RecordView, after = "", signal?: AbortSignal) =>
            query<RecordPage>("record-view", { id, revision, view, after }, signal),
        views: ({ id, revision }: Ref, signal?: AbortSignal) => query<Summary[]>("view-list", { id, revision }, signal),
        getView: ({ id, revision }: Ref, viewId: string, signal?: AbortSignal) => query<SavedView | null>("view-get", { id, revision, viewId }, signal),
        saveView: ({ id, revision }: Ref, view: Ref, title: string, config: CollectionViewConfig) =>
            mutate("view-save", { id, revision, viewId: view.id, viewRevision: view.revision, title, config }),
        removeView: ({ id, revision }: Ref, view: Ref) => mutate("view-delete", { id, revision, viewId: view.id, viewRevision: view.revision }),
        relations: ({ id, revision }: Ref, signal?: AbortSignal) => query<CollectionRelation[]>("relation-list", { id, revision }, signal),
        saveRelation: ({ id, revision }: Ref, relation: CollectionRelation) => mutate("relation-save", { id, revision,
            relationId: relation.id, relationRevision: relation.revision, name: relation.name, targetCollectionId: relation.targetCollectionId, cardinality: relation.cardinality }),
        removeRelation: ({ id, revision }: Ref, relation: Ref) => mutate("relation-delete", { id, revision, relationId: relation.id, relationRevision: relation.revision }),
        relationLinks: ({ id, revision }: Ref, recordId: string, relationId: string, signal?: AbortSignal) =>
            query<string[]>("relation-links", { id, revision, recordId, relationId }, signal),
        saveRelationLinks: ({ id, revision }: Ref, record: Ref, relationId: string, targetIds: readonly string[]) =>
            mutate("relation-links-save", { id, revision, recordId: record.id, recordRevision: record.revision, relationId, targetIds }),
        relationCounts: ({ id, revision }: Ref, recordIds: string[], signal?: AbortSignal) => query<RelationCount[]>("relation-counts", { id, revision, recordIds }, signal),
        backlinks: (recordId: string, after = "", signal?: AbortSignal) => query<BacklinkPage>("record-backlinks", { recordId, after }, signal),
        embeds: (collectionId: string, after = "", signal?: AbortSignal) => query<EmbedLocationPage>("collection-embeds", { collectionId, after }, signal),
        embedLocation: (collectionId: string, blockId: string, signal?: AbortSignal) => query<EmbedLocation | null>("collection-embed-location", { collectionId, blockId }, signal),
        rollups: ({ id, revision }: Ref, recordIds: string[], signal?: AbortSignal) => query<RollupPage>("rollup-read", { id, revision, recordIds }, signal),
        saveRollup: ({ id, revision }: Ref, rollup: Rollup) => mutate("rollup-save", { id, revision, rollup }),
        removeRollup: ({ id, revision }: Ref, rollup: Ref) => mutate("rollup-delete", { id, revision, rollupId: rollup.id, rollupRevision: rollup.revision }),
        async duplicateRecord(collection: Ref, record: Ref, title: string, expectedBodyRevision?: number) {
            const page = await query<Summary | null>("record-page", { id: record.id });
            const documentRevision = page?.revision ?? 0;
            if (expectedBodyRevision !== undefined && documentRevision !== expectedBodyRevision)
                throw Error("Record page changed");
            const newRecordId = resourceID();
            await mutate("record-duplicate", {id:collection.id, revision:collection.revision,
                recordId:record.id, recordRevision:record.revision, documentRevision,
                newRecordId, newDocumentId:resourceID(), title});
            return newRecordId;
        },
        async ensureRecordPage(id: string, signal: AbortSignal) {
            let page = await query<Summary | null>("record-page", { id }, signal);
            if (!page) {
                const record = await query<CollectionRecord | null>("record-get", { id }, signal);
                if (!record || record.id !== id) throw Error("Record unavailable");
                signal.throwIfAborted();
                await mutate("record-page-ensure", { id: record.collectionId, revision: record.collectionRevision,
                    recordId: id, recordRevision: record.revision, documentId: resourceID() });
                page = await query<Summary | null>("record-page", { id }, signal);
            }
            signal.throwIfAborted();
            if (!page) throw Error("Record page unavailable");
            return page.id;
        },
        record: (id: string, signal?: AbortSignal) => query<CollectionRecord | null>("record-get", { id }, signal),
        cells: ({ id, revision }: Ref, recordId: string, after = "", signal?: AbortSignal) =>
            query<CellPage>("record-cells", { id, revision, recordId, after }, signal),
        saveRecord: (collection: Collection, record: RecordWrite, changes: readonly CellChange[] = record.changes ?? []) =>
            mutate("record-save", { id: collection.id, revision: collection.revision, recordId: record.id,
                recordRevision: record.revision, title: record.title, blockId: record.blockId,templateId:record.templateId,templateRevision:record.templateRevision,
                changes: changes.length ? normalizeCellChanges(collection.properties, changes) : [] }),
        removeRecord: ({ id, revision }: Ref, record: Ref) =>
            mutate("record-delete", { id, revision, recordId: record.id, recordRevision: record.revision }),
    };
}
export type CollectionClient = ReturnType<typeof collectionClient>;
