import type { Collection, CollectionClient, CollectionRecord, CellValue, RecordView } from "./collections";
import { validCellValue } from "./cell-values.ts";

export type CollectionRow = CollectionRecord & { values: Record<string, CellValue> };

async function readRow(client: CollectionClient, collection: Collection, item: CollectionRecord, signal: AbortSignal): Promise<CollectionRow> {
    signal.throwIfAborted();
    if (item.collectionId !== collection.id || item.collectionRevision !== collection.revision) throw Error("Collection changed");
    const properties = new Map(collection.properties.map(property => [property.id, property.kind]));
    const values: Record<string, CellValue> = {};
    let cursor = "";
    const seen = new Set<string>();
    do {
        const cells = await client.cells(collection, item.id, cursor, signal);
        for (const cell of cells.items) {
            if (seen.has(cell.propertyId) || !validCellValue(properties.get(cell.propertyId), cell.value)) throw Error("Invalid cell page");
            seen.add(cell.propertyId);
            values[cell.propertyId] = cell.value;
        }
        if (cells.next && (cells.next <= cursor || !seen.has(cells.next))) throw Error("Invalid cell cursor");
        cursor = cells.next;
    } while (cursor);
    return { ...item, values };
}

async function checkRevision(client: CollectionClient, collection: Collection, signal: AbortSignal) {
    const current = await client.get(collection.id, signal);
    if (!current || current.id !== collection.id || current.revision !== collection.revision) throw Error("Collection changed");
    signal.throwIfAborted();
}

/** Read every cell page against the same collection revision. Never publish a partial row. */
export async function readCollectionPage(client: CollectionClient, collection: Collection, after: string, signal: AbortSignal, view?: RecordView) {
    const page = view ? await client.viewRecords(collection, view, after, signal) : await client.records(collection, "", after, signal);
    const rows: CollectionRow[] = [];
    for (const item of page.items) {
        rows.push(await readRow(client, collection, item, signal));
    }
    await checkRevision(client, collection, signal);
    return { rows, next: page.next };
}

/** A linked record is independent of the current view, filter and page. */
export async function readReferencedRecord(client: CollectionClient, collection: Collection, id: string, signal: AbortSignal): Promise<CollectionRow> {
    signal.throwIfAborted();
    const item = await client.record(id, signal);
    if (!item || item.id !== id) throw Error("Record unavailable");
    const row = await readRow(client, collection, item, signal);
    await checkRevision(client, collection, signal);
    return row;
}
