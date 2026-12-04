/** Stable, non-mutating sort using a caller-defined key and comparator. */
export function sortBy<T, K>(items: readonly T[], keyOf: (item: T) => K, compare: (a: K, b: K) => number): T[] {
    return items.map(item => ({ item, key: keyOf(item) }))
        .sort((a, b) => compare(a.key, b.key))
        .map(({ item }) => item);
}
