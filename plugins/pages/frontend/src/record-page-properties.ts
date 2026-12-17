import type { CollectionClient } from "./collections";
import { readReferencedRecord } from "./collection-page.ts";

// The record's owner and all scalar/relationship fields must come from the
// same collection revision. A stale snapshot must never become an edit base.
export async function readRecordPageProperties(client: CollectionClient, id: string, signal: AbortSignal) {
    signal.throwIfAborted();
    const record = await client.record(id, signal);
    if (!record || record.id !== id) throw Error("Record unavailable");
    const collection = await client.get(record.collectionId, signal);
    if (!collection || collection.id !== record.collectionId || collection.revision !== record.collectionRevision)
        throw Error("Collection changed");
    const row = await readReferencedRecord(client, collection, id, signal);
    const [relations, counts, rollups] = await Promise.all([
        client.relations(collection, signal),
        client.relationCounts(collection, [id], signal),
        client.rollups(collection, [id], signal),
    ]);
    const current = await client.get(collection.id, signal);
    signal.throwIfAborted();
    if (!current || current.id !== collection.id || current.revision !== collection.revision)
        throw Error("Collection changed");
    return { collection, row, relations, counts, rollups };
}
export type RecordPageProperties = Awaited<ReturnType<typeof readRecordPageProperties>>;
