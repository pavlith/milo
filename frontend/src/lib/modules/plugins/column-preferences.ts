import { parseColumnState, type ColumnState } from "@milo-platform/view/column-storage";
import type { PreferenceStorage } from "../../platform/types.ts";

// Only the host chooses the profile key. Bound the total per plugin, including
// the snapshot passed to new frames, and merge writes from independent tabs.
const limit = 65_536;
export function pluginColumnPreferences(storage: PreferenceStorage, owner: string) {
    const key = "milo.workbench.columns." + owner;

    function read() {
        const tables = new Map<string, ColumnState>();
        const raw = storage.getItem(key);
        try {
            if (!raw || raw.length > limit) return tables;
            const data: unknown = JSON.parse(raw);
            if (!data || typeof data !== "object" || Array.isArray(data)) return tables;
            for (const [id, value] of Object.entries(data)) {
                const state = parseColumnState(value);
                if (state) tables.set(id, state);
            }
        } catch { /* Invalid JSON starts with defaults. */ }
        return tables;
    }

    function snapshot() {
        try {
            return read();
        } catch {
            return new Map<string, ColumnState>();
        }
    }

    function write(tableId: unknown, value: unknown) {
        if (typeof tableId !== "string" || !tableId || tableId.length > 128) return;
        const state = parseColumnState(value);
        if (!state && value !== null) return;
        try {
            // A failed read must not replace another table's preferences.
            const tables = read();
            if (state) tables.set(tableId, state);
            else tables.delete(tableId);
            const raw = JSON.stringify(Object.fromEntries(tables));
            if (raw.length > limit) return;
            if (tables.size) storage.setItem(key, raw);
            else storage.removeItem(key);
        } catch { /* The frame retains the session layout. */ }
    }

    return { snapshot, write };
}
