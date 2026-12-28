import type { TableColumn, TableSort } from "./data-table.svelte";
import { moveColumn, restoreColumns, type ColumnEntry } from "./column-state.ts";
import { loadColumns, saveColumns, type ColumnStorage } from "./column-storage.ts";

export function createTableColumns(tableId: string, schema: () => readonly TableColumn[], storage?: ColumnStorage) {
    let saved = $state.raw(loadColumns(storage, tableId));
    const entries = $derived(restoreColumns(schema(), saved));
    const visible = $derived(entries.filter(entry => entry.visible).map(entry => entry.column));

    function commit(next: readonly ColumnEntry[], sort = saved?.sort) {
        saved = {
            version: 1,
            order: next.map(entry => entry.column.id),
            hidden: next.filter(entry => !entry.visible).map(entry => entry.column.id),
            ...(sort ? { sort } : {}),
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
        get sort() { return saved?.sort; },
        sortBy(sort: TableSort) { commit(entries, sort); },
        canToggle,
        toggle(id: string) {
            const current = entries.find(entry => entry.column.id === id);
            if (!current || !canToggle(current)) return;
            commit(entries.map(entry => entry === current ? { ...entry, visible: !entry.visible } : entry));
        },
        move(id: string, target: string) {
            const next = moveColumn(entries, id, target);
            if (next !== entries) commit(next);
        },
        showOnly(ids: readonly string[]) {
            const byID = new Map(schema().map(column => [column.id, column]));
            const shown = new Set(ids.filter(id => byID.has(id)));
            if (!shown.size) return this.reset();
            const order = [...new Set([...shown, ...byID.keys()])];
            commit(order.map(id => {
                const column = byID.get(id)!;
                return { column, visible: shown.has(id) || column.hideable === false };
            }));
        },
        reset() {
            if (saved?.sort) {
                commit(restoreColumns(schema()), saved.sort);
                return;
            }
            saved = undefined;
            saveColumns(storage, tableId, null);
        },
    };
}

export type TableColumns = ReturnType<typeof createTableColumns>;
