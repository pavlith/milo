export interface TableSort {
    column: string;
    direction: "ascending" | "descending";
}

export interface ColumnState {
    version: 1;
    order: string[];
    hidden: string[];
    sort?: TableSort;
}

export interface ColumnStorage {
    read(tableId: string): ColumnState | undefined;
    write(tableId: string, value: ColumnState | null): void;
}

function ids(value: unknown): value is string[] {
    return Array.isArray(value) && value.every(id => typeof id === "string" && id.length > 0) &&
        new Set(value).size === value.length;
}

export function parseColumnState(value: unknown): ColumnState | undefined {
    if (!value || typeof value !== "object") return;
    const { version, order, hidden, sort } = value as Partial<ColumnState>;
    if (version !== 1 || !ids(order) || !ids(hidden)) return;
    if (sort && typeof sort.column === "string" && sort.column &&
        (sort.direction === "ascending" || sort.direction === "descending")) {
        return { version, order, hidden, sort: { column: sort.column, direction: sort.direction } };
    }
    return { version, order, hidden };
}

export function loadColumns(storage: ColumnStorage | undefined, tableId: string) {
    try {
        return parseColumnState(storage?.read(tableId));
    } catch {
        return undefined;
    }
}

export function saveColumns(storage: ColumnStorage | undefined, tableId: string, value: ColumnState | null) {
    try {
        storage?.write(tableId, value);
    } catch {
        // Keep the live layout usable when the profile is unavailable.
    }
}
