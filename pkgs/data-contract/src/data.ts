import type { ResourceRef, ResourceDescriptor } from "./resource.ts";

export type FieldKind =
    | "text"
    | "number"
    | "checkbox"
    | "date"
    | "reference"
    | "longtext"
    | "datetime"
    | "email"
    | "phone"
    | "select"
    | "multiselect"
    | "currency"
    | "json"
    | "color"
    | "location"
    | "file"
    | "multifile"
    | "integer"
    | "duration"
    | "url"
    | "multireference";
export type JSONValue = null | boolean | number | string | JSONValue[] | { [key: string]: JSONValue };
export interface FieldConfig {
    optionLabels?: Record<string, string>;
    currency?: string;
    precision?: number;
    allowedOwners?: string[];
    allowedTypes?: string[];
    default?: JSONValue;
}
export interface Field {
    config?: FieldConfig;
    id: string;
    name: string;
    kind: FieldKind;
    required: boolean;
    options?: string[];
}
export interface FieldType {
    kind: FieldKind;
    sqlite: "TEXT" | "REAL" | "INTEGER";
    options: boolean;
}
export interface Collection {
    groupId?: string;
    id: string;
    owner: string;
    name: string;
    revision: number;
    created: number;
    updated: number;
    archived: boolean;
}
export interface Group {
    id: string;
    owner: string;
    name: string;
    created: number;
}
export interface CollectionSchema {
    collection: Collection;
    groupId?: string;
    fields: Field[];
}
export interface Page<T> {
    items: T[];
    next?: string;
}
export interface DataRecord {
    id: string;
    revision: number;
    created: number;
    updated: number;
    values: Record<string, JSONValue>;
}
export interface RecordPage extends Page<DataRecord> {
    schemaRevision: number;
}
export interface Filter {
    op:
        | "and"
        | "or"
        | "not"
        | "eq"
        | "ne"
        | "lt"
        | "lte"
        | "gt"
        | "gte"
        | "isNull"
        | "isNotNull"
        | "contains"
        | "startsWith"
        | "endsWith"
        | "notContains"
        | "between"
        | "in"
        | "notIn"
        | "hasAny"
        | "hasAll"
        | "has";
    fieldId?: string;
    value?: JSONValue;
    children?: Filter[];
}
export interface SortField {
    fieldId: string;
    descending?: boolean;
}
export interface SavedQuery {
    filter?: Filter;
    sort?: SortField[];
    fields: string[] | null;
    text?: string;
    count?: boolean;
}
export interface RecordQuery {
    schemaRevision: number;
    filter?: Filter;
    sort?: SortField[];
    fields?: string[] | null;
    after?: string;
    limit: number;
    count?: boolean;
    text?: string;
}
export interface QueryResult extends RecordPage {
    total?: number;
}
export interface RecordMutation {
    kind: "create" | "update" | "delete";
    id: string;
    revision?: number;
    values?: Record<string, JSONValue>;
}
export interface CollectionMutation {
    collectionId: string;
    schemaRevision: number;
    operations: RecordMutation[];
}
export interface MutationReceipt {
    id: string;
    revision?: number;
    deleted?: boolean;
}
export interface CollectionReceipt {
    collectionId: string;
    results: MutationReceipt[];
}
export interface RevisionReceipt {
    revision: number;
}
export interface IndexSpec {
    id: string;
    kind: "normal" | "unique" | "fts";
    fields: string[];
}
export interface DataSchemaDeclaration {
    namespace: string;
    version: number;
    name: string;
    fields: Field[];
    indexes?: IndexSpec[];
}

export interface DataSchemaRegistration {
    namespace: string;
    version: number;
    collectionId: string;
    revision: number;
}

export interface IndexCatalog {
    schemaRevision: number;
    indexes: IndexSpec[];
}
export interface RecordRelation {
    collectionId: string;
    recordId: string;
    fieldId: string;
    position: number;
    target: ResourceRef;
}
export interface RelationPage {
    items: RecordRelation[];
    nextOffset?: number;
}
export interface Expression {
    op: string;
    fieldId?: string;
    value?: JSONValue;
    args?: Expression[];
}
export interface ComputedSpec {
    expression?: Expression;
    direction?: "incoming" | "outgoing";
    id: string;
    name: string;
    kind: "formula" | "rollup";
    operation?: string;
    sourceCollection?: string;
    relationField?: string;
    valueField?: string;
}
export interface ComputedValue {
    definition: ComputedSpec;
    valid: boolean;
    value: JSONValue;
}
export interface ChangeEvent {
    actor?: string;
    sequence: number;
    transactionId: string;
    collectionId: string;
    recordId?: string;
    kind: string;
    revision: number;
    at: number;
    fields?: string[];
}
export interface ChangePage {
    prunedThrough: number;
    resetRequired: boolean;
    items: ChangeEvent[];
    next: number;
    more: boolean;
}
export interface ChangeQuery {
    collectionId?: string;
    recordId?: string;
    after: number;
    limit: number;
}
export interface ViewSpec {
    id: string;
    name: string;
    kind: "table" | "list" | "gallery" | "board" | "calendar";
    query: SavedQuery;
    groupField?: string;
    dateField?: string;
}
export interface ViewCatalog {
    schemaRevision: number;
    views: { definition: ViewSpec; valid: boolean }[];
}

export interface CollectionDependencies {
    records: number;
    incomingRelations: number;
    outgoingRelations: number;
    computedDependents: number;
    views: number;
    indexes: number;
}

export type DataStoreCall = <T>(
    method: "data.store.read" | "data.store.write",
    params: { operation: string; input: object },
    signal?: AbortSignal,
) => Promise<T>;

export interface PackageSummary {
    collections: string[];
    fields: number;
    records: number;
}

export function createDataStore(call: DataStoreCall) {
    return {
        resolveSchema: (namespace: string, signal?: AbortSignal) =>
            call<DataSchemaRegistration>("data.store.read", { operation: "schema.resolve", input: { namespace } }, signal),
        exportPackage: (ids: string[], signal?: AbortSignal) =>
            call<string>("data.store.read", { operation: "package.export", input: { ids } }, signal),
        importPackage: (payload: string, preview: boolean, signal?: AbortSignal) =>
            call<PackageSummary>("data.store.write", { operation: "package.import", input: { payload, preview } }, signal),
        resolveResources: (refs: ResourceRef[], signal?: AbortSignal) =>
            call<ResourceDescriptor[]>("data.store.read", { operation: "resource.resolve", input: { refs } }, signal),
        previewResource: (ref: ResourceRef, signal?: AbortSignal) =>
            call<{ ref: ResourceRef; fields: { label: { en: string; ru: string }; value: string }[] }>(
                "data.store.read",
                { operation: "resource.preview", input: { ref } },
                signal,
            ),
        listProviders: (signal?: AbortSignal) =>
            call<ProviderMetadata[]>("data.store.read", { operation: "provider.list", input: {} }, signal),
        searchProviders: (input: { ids: string[]; query: string; limit: number; sortByTitle?: boolean }, signal?: AbortSignal) =>
            call<{ items: ProviderRecord[]; unavailable?: string[]; truncated: boolean }>("data.store.read", { operation: "provider.search", input }, signal),
        getProviderRecord: (input: { id: string; ref: ResourceRef }, signal?: AbortSignal) =>
            call<ProviderRecord>("data.store.read", { operation: "provider.get", input }, signal),
        migrateSchema: (input: SchemaMigrationRequest, signal?: AbortSignal) =>
            call<SchemaMigrationResult>(
                input.preview ? "data.store.read" : "data.store.write",
                { operation: "schema.migrate", input },
                signal,
            ),
        renameGroup: (input: { id: string; name: string }, signal?: AbortSignal) =>
            call<Group>("data.store.write", { operation: "group.rename", input }, signal),
        deleteGroup: (id: string, signal?: AbortSignal) =>
            call<object>("data.store.write", { operation: "group.delete", input: { id } }, signal),
        updateCollection: (
            input: { collectionId: string; revision: number; name: string; archived: boolean },
            signal?: AbortSignal,
        ) => call<Collection>("data.store.write", { operation: "collection.update", input }, signal),
        inspectDependencies: (collectionId: string, signal?: AbortSignal) =>
            call<CollectionDependencies>(
                "data.store.read",
                { operation: "collection.dependencies", input: { collectionId } },
                signal,
            ),
        deleteCollection: (input: { collectionId: string; revision: number; confirm: boolean }, signal?: AbortSignal) =>
            call<object>("data.store.write", { operation: "collection.delete", input }, signal),
        fieldTypes: (signal?: AbortSignal) =>
            call<FieldType[]>("data.store.read", { operation: "field.types", input: {} }, signal),
        listGroups: (input: { after?: string; limit: number }, signal?: AbortSignal) =>
            call<Page<Group>>("data.store.read", { operation: "group.list", input }, signal),
        createGroup: (input: { id: string; name: string }, signal?: AbortSignal) =>
            call<Group>("data.store.write", { operation: "group.create", input }, signal),
        listCollections: (input: { after?: string; limit: number }, signal?: AbortSignal) =>
            call<Page<Collection>>("data.store.read", { operation: "collection.list", input }, signal),
        getCollection: (collectionId: string, signal?: AbortSignal) =>
            call<Collection>("data.store.read", { operation: "collection.get", input: { collectionId } }, signal),
        createCollection: (input: { id: string; name: string }, signal?: AbortSignal) =>
            call<Collection>("data.store.write", { operation: "collection.create", input }, signal),
        getSchema: (collectionId: string, signal?: AbortSignal) =>
            call<CollectionSchema>("data.store.read", { operation: "schema.get", input: { collectionId } }, signal),
        replaceSchema: (
            input: { collectionId: string; revision: number; groupId?: string; fields: Field[] },
            signal?: AbortSignal,
        ) => call<RevisionReceipt>("data.store.write", { operation: "schema.replace", input }, signal),
        findRecord: (input: { collectionId: string; recordId: string; fields: string[] }, signal?: AbortSignal) =>
            call<DataRecord | null>("data.store.read", { operation: "record.find", input }, signal),
        getRecord: (input: { collectionId: string; recordId: string }, signal?: AbortSignal) =>
            call<DataRecord>("data.store.read", { operation: "record.get", input }, signal),
        listRecords: (input: { collectionId: string; after?: string; limit: number }, signal?: AbortSignal) =>
            call<RecordPage>("data.store.read", { operation: "record.list", input }, signal),
        queryRecords: (input: { collectionId: string; query: RecordQuery }, signal?: AbortSignal) =>
            call<QueryResult>("data.store.read", { operation: "record.query", input }, signal),
        previewCollections: (collections: CollectionMutation[], signal?: AbortSignal) =>
            call<CollectionReceipt[]>(
                "data.store.write",
                { operation: "record.preview", input: { collections } },
                signal,
            ),

        mutateCollections: (collections: CollectionMutation[], signal?: AbortSignal) =>
            call<CollectionReceipt[]>(
                "data.store.write",
                { operation: "record.mutate", input: { collections } },
                signal,
            ),
        getIndexes: (collectionId: string, signal?: AbortSignal) =>
            call<IndexCatalog>("data.store.read", { operation: "indexes.get", input: { collectionId } }, signal),
        replaceIndexes: (
            input: { collectionId: string; revision: number; indexes: IndexSpec[] },
            signal?: AbortSignal,
        ) => call<RevisionReceipt>("data.store.write", { operation: "indexes.replace", input }, signal),
        listRecordRelations: (
            input: { collectionId: string; recordId: string; offset: number; limit: number },
            signal?: AbortSignal,
        ) => call<RelationPage>("data.store.read", { operation: "relation.list", input }, signal),
        listBacklinks: (input: { target: ResourceRef; offset: number; limit: number }, signal?: AbortSignal) =>
            call<RelationPage>("data.store.read", { operation: "relation.backlinks", input }, signal),
        listComputed: (collectionId: string, signal?: AbortSignal) =>
            call<ComputedSpec[]>("data.store.read", { operation: "computed.list", input: { collectionId } }, signal),
        readComputed: (input: { collectionId: string; recordId: string; revision: number }, signal?: AbortSignal) =>
            call<ComputedValue[]>("data.store.read", { operation: "computed.read", input }, signal),
        replaceComputed: (
            input: { collectionId: string; revision: number; definitions: ComputedSpec[] },
            signal?: AbortSignal,
        ) => call<RevisionReceipt>("data.store.write", { operation: "computed.replace", input }, signal),
        listChanges: (input: ChangeQuery, signal?: AbortSignal) =>
            call<ChangePage>("data.store.read", { operation: "changes.list", input }, signal),
        listViews: (collectionId: string, signal?: AbortSignal) =>
            call<ViewCatalog>("data.store.read", { operation: "views.list", input: { collectionId } }, signal),
        replaceViews: (input: { collectionId: string; revision: number; views: ViewSpec[] }, signal?: AbortSignal) =>
            call<RevisionReceipt>("data.store.write", { operation: "views.replace", input }, signal),
        queryView: (
            input: { collectionId: string; viewId: string; revision: number; after?: string; limit: number },
            signal?: AbortSignal,
        ) => call<QueryResult>("data.store.read", { operation: "views.query", input }, signal),
    };
}

export type DataStoreClient = ReturnType<typeof createDataStore>;

export interface SchemaMigrationRequest {
    collectionId: string;
    revision: number;
    groupId?: string;
    fields: Field[];
    convertFields?: string[];
    dropFields?: string[];
    backfill?: Record<string, JSONValue>;
    preview: boolean;
}
export interface SchemaMigrationResult {
    revision: number;
    records: number;
    incompatible: number;
    issues: { recordId: string; fieldId: string; reason: string }[];
    dependencies: CollectionDependencies;
    applied: boolean;
}

export interface ProviderMetadata {
    id: string;
    owner: string;
    resourceType: string;
    title: string;
    titleRU: string;
    read: boolean;
    search: boolean;
    write: boolean;
}
export interface ProviderRecord {
    ref: ResourceRef;
    title: string;
    revision?: string;
}
