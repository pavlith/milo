import type { CollectionClient, CollectionViewConfig } from "./collections";
import { readCollectionPage } from "./collection-page.ts";
import { visibleProperties } from "./collection-layout.ts";

export async function readEmbeddedCollection(client: CollectionClient, collectionId: string, viewId: string | null, signal: AbortSignal, cursor?: { after: string; revision: number; viewRevision: number }) {
    signal.throwIfAborted();
    const collection = await client.get(collectionId, signal);
    signal.throwIfAborted();
    if (!collection) return { status: "missing" } as const;
    if (collection.id !== collectionId) throw Error("Invalid collection");
    const saved = viewId ? await client.getView(collection, viewId, signal) : null;
    signal.throwIfAborted();
    if (viewId && (!saved || saved.id !== viewId || !saved.valid)) {
        return { status: "viewMissing", collection } as const;
    }
    const config: CollectionViewConfig = saved?.config ?? { version: 1, layout: "table", query: { sort: [], group: "" }, columns: [], hidden: [] };
    const after = cursor?.revision === collection.revision && cursor.viewRevision === (saved?.revision ?? 0) ? cursor.after : "";
    const page = await readCollectionPage(client, collection, after, signal, saved ? config.query : undefined);
    const recordIds = page.rows.map(row => row.id);
    const relations = await client.relations(collection, signal);
    const counts = await client.relationCounts(collection, recordIds, signal);
    const rollups = await client.rollups(collection, recordIds, signal);
    const current = await client.get(collectionId, signal);
    signal.throwIfAborted();
    if (!current || current.id !== collectionId || current.revision !== collection.revision) throw Error("Collection changed");
    const properties = visibleProperties(collection.properties, config);
    return { status: "ready", collection, saved, config, properties, after, page, relations, counts, rollups } as const;
}
