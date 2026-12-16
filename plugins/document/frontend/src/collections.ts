import { ownedClient, type OwnedTransport } from "@milo-platform/plugin-ui/workspace";
import { owner, type Ref, type Summary } from "./client";

import type { PropertyKind } from "./cell-values";
export { propertyKinds, validCellValue, normalizeCellValue, normalizeCellChanges } from "./cell-values";
export type { PropertyKind, CellValue, CellChange } from "./cell-values";
export type CollectionProperty = { id: string; name: string; kind: PropertyKind; position: number };
export type Collection = Summary & { properties: CollectionProperty[] };
export type CollectionPage = { items: Summary[]; next: string };

// Storage contract only. Collection views and typed cell editors follow
// after records are implemented; the existing view package renders them.
export function collectionClient(transport: OwnedTransport) {
    const { query, mutate } = ownedClient(owner, transport);
    return {
        list: (search = "", after = "", signal?: AbortSignal) =>
            query<CollectionPage>("collection-list", { search, after }, signal),
        get: (id: string, signal?: AbortSignal) => query<Collection | null>("collection-get", { id }, signal),
        save: ({ id, revision }: Ref, title: string) => mutate("collection-save", { id, revision, title }),
        remove: ({ id, revision }: Ref) => mutate("collection-delete", { id, revision }),
        saveProperty: ({ id, revision }: Ref, property: { id: string; name: string; kind: PropertyKind }, create: boolean) =>
            mutate("property-save", { id, revision, propertyId: property.id, name: property.name, kind: property.kind, create }),
        removeProperty: ({ id, revision }: Ref, propertyId: string) =>
            mutate("property-delete", { id, revision, propertyId }),
    };
}
export type CollectionClient = ReturnType<typeof collectionClient>;
