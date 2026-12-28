import type { CollectionSchema, CollectionMutation, DataRecord, JSONValue } from "@milo-platform/data-contract/data";

const format = "milo.data.rows/1";

export function exportRows(schema: CollectionSchema, rows: DataRecord[]) {
    return JSON.stringify({
        format, collectionId: schema.collection.id, schemaRevision: schema.collection.revision,
        fields: schema.fields.map(({ id, name, kind }) => ({ id, name, kind })),
        rows: rows.map(({ id, values }) => ({ id, values })),
    }, null, 2);
}

// Accept a same-schema package with stable IDs or a plain JSON array keyed by
// display name. Never accept caller-supplied operations or owner identities.
export function importRows(schema: CollectionSchema, text: string): CollectionMutation {
    if (new TextEncoder().encode(text).length > 4 * 1024 * 1024) throw Error("size");
    const source = JSON.parse(text, (_key, value) => {
        if (typeof value === "number" && (!Number.isFinite(value) || (Number.isInteger(value) && !Number.isSafeInteger(value)))) throw Error("precision");
        return value;
    });
    const plain = Array.isArray(source);
    if (!plain && (source?.format !== format || source.collectionId !== schema.collection.id ||
        source.schemaRevision !== schema.collection.revision)) throw Error("schema");
    const rows = plain ? source : source.rows;
    if (!Array.isArray(rows) || !rows.length || rows.length > 100) throw Error("rows");
    const keys = new Map(schema.fields.map(f => [plain ? f.name : f.id, f.id]));
    if (keys.size !== schema.fields.length) throw Error("ambiguous");
    const ids = new Set<string>();
    return {
        collectionId: schema.collection.id, schemaRevision: schema.collection.revision,
        operations: rows.map(row => {
            const id = plain ? crypto.randomUUID().replaceAll("-", "") : row.id;
            if (typeof id !== "string" || !/^[0-9a-f]{32}$/.test(id) || ids.has(id)) throw Error("id");
            ids.add(id);
            const input = plain ? row : row.values;
            if (!input || Array.isArray(input) || typeof input !== "object") throw Error("row");
            const values: Record<string, JSONValue> = {};
            for (const [key, value] of Object.entries(input)) {
                const field = keys.get(key);
                if (!field) throw Error("field");
                values[field] = value as JSONValue;
            }
            return { kind: "create", id, values };
        }),
    };
}
