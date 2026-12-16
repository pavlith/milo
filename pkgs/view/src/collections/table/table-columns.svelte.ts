import type { TableColumn } from "./data-table.svelte";
import { moveColumn, restoreColumns, type ColumnEntry } from "./column-state.ts";
import { loadColumns, saveColumns, type ColumnStorage } from "./column-storage.ts";

export function createTableColumns(tableId: string, schema: () => readonly TableColumn[], storage?: ColumnStorage) {
    let saved = $state.raw(loadColumns(storage, tableId));
    const entries = $derived(restoreColumns(schema(), saved));
    const visible = $derived(entries.filter(entry => entry.visible).map(entry => entry.column));

    function commit(next: readonly ColumnEntry[]) {
        if (next === entries) return;
        saved = {
            version: 1,
            order: next.map(entry => entry.column.id),
            hidden: next.filter(entry => !entry.visible).map(entry => entry.column.id),
        };
        saveColumns(storage, tableId, saved);
    }

    function canToggle({ column, visible: shown }: ColumnEntry) {
        return column.hideable !== false && (!shown || visible.length > 1);
    }

    return {
        tableId,
        get entries() { return entries; },
        get visible() { return visible; },
        canToggle,
        toggle(id: string) {
            const current = entries.find(entry => entry.column.id === id);
            if (!current || !canToggle(current)) return;
            commit(entries.map(entry => entry === current ? { ...entry, visible: !entry.visible } : entry));
        },
        move(id: string, target: string) {
            commit(moveColumn(entries, id, target));
        },
        reset() {
            saved = undefined;
            saveColumns(storage, tableId, null);
        },
    };
}

export type TableColumns = ReturnType<typeof createTableColumns>;
