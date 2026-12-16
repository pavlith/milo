import type { TableColumn } from "./data-table.svelte";
import type { ColumnState } from "./column-storage.ts";

export interface ColumnEntry {
    column: TableColumn;
    visible: boolean;
}

// Reinsert fixed columns at their schema indices. New movable columns follow
// the surviving user order, in declaration order, even after schema changes.
export function restoreColumns(schema: readonly TableColumn[], saved?: ColumnState): ColumnEntry[] {
    const byId = new Map(schema.map(column => [column.id, column]));
    for (const column of schema) {
        for (const alias of column.previousIds ?? []) {
            if (!byId.has(alias)) byId.set(alias, column);
        }
    }
    const hidden = new Set(saved?.hidden);
    const entries = new Map<string, ColumnEntry>();
    for (const id of saved?.order ?? []) {
        const column = byId.get(id);
        if (!column || entries.has(column.id)) continue;
        entries.set(column.id, { column, visible: column.hideable === false || !hidden.has(id) });
    }
    for (const column of schema) {
        if (!entries.has(column.id)) {
            entries.set(column.id, { column, visible: column.hideable === false || column.defaultVisible !== false });
        }
    }
    const movable = [...entries.values()].filter(entry => entry.column.reorderable !== false);
    let next = 0;
    const result = schema.map(column => column.reorderable === false ? entries.get(column.id)! : movable[next++]);
    if (result.length && !result.some(entry => entry.visible)) result[0].visible = true;
    return result;
}

export function moveColumn(entries: readonly ColumnEntry[], id: string, target: string): readonly ColumnEntry[] {
    const movable = entries.filter(entry => entry.column.reorderable !== false);
    const from = movable.findIndex(entry => entry.column.id === id);
    const to = movable.findIndex(entry => entry.column.id === target);
    if (from < 0 || to < 0 || from === to) return entries;
    movable.splice(to, 0, ...movable.splice(from, 1));
    let next = 0;
    return entries.map(entry => entry.column.reorderable === false ? entry : movable[next++]);
}
