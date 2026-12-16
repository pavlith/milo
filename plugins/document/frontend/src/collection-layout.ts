import type { CollectionProperty, CellValue } from "./collections";
import type { CollectionRow } from "./collection-page";

type BoardGroup = { key: string; value: CellValue };
function groupValue(row: CollectionRow, field: string): CellValue {
    if (!field) return null;
    return field === "title" ? row.title : row.values[field] ?? null;
}
function valueKey(value: CellValue): string { return JSON.stringify(value); }
export function boardKey(row: CollectionRow, field: string): string {
    return valueKey(groupValue(row, field));
}
/** Page-local buckets. For booleans, keep all three possible columns visible. */
export function boardGroups(rows: readonly CollectionRow[], field: string, properties: readonly CollectionProperty[]): BoardGroup[] {
    if (!field) return [{key:valueKey(null),value:null}];
    const groups = new Map<string, CellValue>();
    if (properties.find(p => p.id === field)?.kind === "checkbox") {
        for (const value of [false,true,null]) groups.set(valueKey(value),value);
    }
    for (const row of rows) {
        const value = groupValue(row,field);
        groups.set(valueKey(value),value);
    }
    return [...groups].map(([key,value]) => ({key,value}));
}
