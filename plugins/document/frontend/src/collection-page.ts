import type { Collection, CollectionClient, CollectionRecord, CellValue, RecordView } from "./collections";
import { validCellValue } from "./cell-values.ts";

export type CollectionRow = CollectionRecord & { values: Record<string, CellValue> };

/** Read every cell page against the same collection revision. Never publish a partial row. */
export async function readCollectionPage(client: CollectionClient, collection: Collection, after: string, signal: AbortSignal, view?: RecordView) {
    const page = view ? await client.viewRecords(collection, view, after, signal) : await client.records(collection, "", after, signal);
    const properties = new Map(collection.properties.map(property => [property.id, property.kind]));
    const rows: CollectionRow[] = [];
    for (const item of page.items) {
        signal.throwIfAborted();
        if (item.collectionId !== collection.id || item.collectionRevision !== collection.revision) throw Error("Collection changed");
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
        rows.push({ ...item, values });
    }
    const current = await client.get(collection.id, signal);
    if (!current || current.revision !== collection.revision) throw Error("Collection changed");
    signal.throwIfAborted();
    return { rows, next: page.next };
}
