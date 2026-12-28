/** Tree selection follows loaded, visible order; remote rows remain caller-owned. */
export function selectTreeRange<K>(order: readonly K[], selected: readonly K[], anchor: K | undefined,
    key: K, options: { toggle?: boolean; range?: boolean; additive?: boolean } = {}): K[] {
    if (!order.includes(key)) return [...selected];
    const start = anchor === undefined ? -1 : order.indexOf(anchor);
    if (options.range && start >= 0) {
        const end = order.indexOf(key);
        const range = order.slice(Math.min(start, end), Math.max(start, end) + 1);
        return options.additive ? [...new Set([...selected, ...range])] : [...range];
    }
    if (options.toggle) return selected.includes(key) ? selected.filter(value => value !== key) : [...selected, key];
    return [key];
}

/** Find ancestors without changing sibling order or requiring a complete remote tree. */
export function treeAncestors<T, K>(nodes: readonly T[], key: K, keyOf: (node: T) => K,
    children: (node: T) => readonly T[] | undefined): T[] | undefined {
    for (const node of nodes) {
        if (keyOf(node) === key) return [];
        const path = treeAncestors(children(node) ?? [], key, keyOf, children);
        if (path) return [node, ...path];
    }
}
