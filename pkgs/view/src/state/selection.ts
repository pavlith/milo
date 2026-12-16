/** Toggle a stable key without mutating the existing ordered selection. */
export function toggleSelection<K extends string | number>(selected: K[], key: K, limit: number): K[] {
    if (selected.includes(key)) return selected.filter(item => item !== key);
    return selected.length < limit ? [...selected, key] : selected;
}

export function selectedCount<K>(selected: readonly K[]): number {
    return selected.length;
}

export function clearSelection<K>(): K[] {
    return [];
}

export function selectPage<T, K extends string | number>(items: readonly T[], keyOf: (item: T) => K, limit: number): K[] {
    const keys = new Set<K>();
    for (const item of items) {
        if (keys.size >= limit) break;
        keys.add(keyOf(item));
    }
    return [...keys];
}

/** Reconcile only against a complete, caller-authoritative set of keys. */
export function reconcileSelection<K>(selected: readonly K[], available: ReadonlySet<K>): K[] {
    return selected.filter((key) => available.has(key));
}

/** Resolve loaded items in collection order without dropping other selected keys. */
export function resolveSelection<T, K>(items: readonly T[], selected: readonly K[], keyOf: (item: T) => K): T[] {
    const keys = new Set(selected);
    return items.filter((item) => keys.has(keyOf(item)));
}

/** A single loaded selection can drive a read-only inspector; bulk selection cannot. */
export function singleSelectedResource<T>(items: readonly T[], selected: readonly string[], keyOf: (item: T) => string): string | undefined {
    if (selected.length !== 1) return undefined;
    return items.some(item => keyOf(item) === selected[0]) ? selected[0] : undefined;
}
