import { parseResourceRef } from "@milo-platform/plugin-ui/resource";

export const propertyKinds = ["text", "number", "checkbox", "date", "reference"] as const;
export type PropertyKind = typeof propertyKinds[number];
export type CellValue = string | number | boolean | null;
export type CellChange = { propertyId: string; value: CellValue };
export const maxCellTextBytes = 2048;
export const maxCellJSONBytes = 8192;
export const maxCollectionProperties = 32;

const encoder = new TextEncoder();
const controls = /\p{Cc}/u;
function validScalarText(value: string) {
    // Reject lone UTF-16 surrogates instead of silently replacing them
    // with U+FFFD during UTF-8 encoding.
    for (const point of value) {
        const code = point.codePointAt(0)!;
        if (code >= 0xD800 && code <= 0xDFFF) return false;
    }
    return true;
}

function validDate(value: string): boolean {
    const match = /^([0-9]{4})-([0-9]{2})-([0-9]{2})$/.exec(value);
    if (!match || match[0] !== value) return false;
    const year = Number(match[1]), month = Number(match[2]), day = Number(match[3]);
    const leap = year % 4 === 0 && (year % 100 !== 0 || year % 400 === 0);
    const days = [31, leap ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];
    return year >= 1 && month >= 1 && month <= 12 && day >= 1 && day <= days[month - 1];
}

/** Validates syntax only; references are never permission grants. */
export function validCellValue(kind: unknown, value: unknown): value is CellValue {
    if (!propertyKinds.includes(kind as PropertyKind)) return false;
    if (value === null) return true;
    switch (kind) {
        case "text":
            return typeof value === "string" && validScalarText(value) &&
                encoder.encode(value).length <= maxCellTextBytes && !controls.test(value.replace(/[\n\t]/g, ""));
        case "number":
            return typeof value === "number" && Number.isFinite(value) && Math.abs(value) <= Number.MAX_SAFE_INTEGER;
        case "checkbox":
            return typeof value === "boolean";
        case "date":
            return typeof value === "string" && validDate(value);
        case "reference":
            return typeof value === "string" && !!parseResourceRef(value);
        default:
            return false;
    }
}

export function normalizeCellValue(kind: unknown, value: unknown): CellValue {
    if (!validCellValue(kind, value)) throw new TypeError("Invalid collection cell");
    return typeof value === "number" && value === 0 ? 0 : value;
}

function validID(id: unknown): id is string {
    return typeof id === "string" && id.length === 32 && /^[0-9a-f]{32}$/.test(id);
}

export function normalizeCellChanges(
    properties: readonly { id: string; kind: PropertyKind }[],
    changes: readonly { propertyId: string; value: unknown }[],
): CellChange[] {
    if (properties.length > maxCollectionProperties || changes.length === 0 || changes.length > maxCollectionProperties)
        throw new TypeError("Invalid collection patch");
    const kinds = new Map<string, PropertyKind>();
    for (const property of properties) {
        if (!validID(property.id) || !propertyKinds.includes(property.kind) || kinds.has(property.id))
            throw new TypeError("Invalid collection schema");
        kinds.set(property.id, property.kind);
    }
    const seen = new Set<string>();
    return changes.map(change => {
        const kind = kinds.get(change.propertyId);
        if (!kind || seen.has(change.propertyId)) throw new TypeError("Unknown or duplicate property");
        seen.add(change.propertyId);
        return { propertyId: change.propertyId, value: normalizeCellValue(kind, change.value) };
    });
}

// Convert a form value without bypassing the domain's typed cell validator.
export function cellInputValue(kind: PropertyKind, value: string): CellValue {
    if (kind === "checkbox") {
        if (value === "") return null;
        if (value === "true" || value === "false") return value === "true";
        throw new TypeError("Invalid checkbox");
    }
    if (kind === "number") return value.trim() === "" ? null : Number(value);
    return value === "" && kind !== "text" ? null : value;
}
