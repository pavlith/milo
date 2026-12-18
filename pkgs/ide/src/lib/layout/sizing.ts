import { findLayoutNode, parseLayoutSnapshot, type LayoutNode, type LayoutSnapshot } from './model.ts';

/** Resolve mixed units, then normalize projected siblings to PaneForge percentages. */
export function panePercentages(nodes: readonly LayoutNode[], extent: number): number[] {
    const expanded = nodes.map((node) =>
        node.size.unit === 'collapsed' ? node.size.restore : node.size
    );
    const fixed = expanded.map((size) =>
        size.unit === 'percent'
            ? size.value / 100
            : size.unit === 'px' && extent > 0
              ? Math.min(Number.MAX_VALUE, size.value / extent)
              : 0
    );
    const remaining = Math.max(0, 1 - fixed.reduce((sum, size) => sum + size, 0));
    const flexScale = Math.max(1, ...expanded.map((size) => (size.unit === 'flex' ? size.value : 0)));
    const flexTotal = expanded.reduce(
        (sum, size) => sum + (size.unit === 'flex' ? size.value / flexScale : 0),
        0
    );
    const values = expanded.map((size, index) =>
        size.unit === 'flex'
            ? ((remaining || 0.01) * (size.value / flexScale)) / flexTotal
            : fixed[index]
    );
    const scale = Math.max(...values);
    const total = scale > 0 ? values.reduce((sum, size) => sum + size / scale, 0) : 0;
    return values.map((size) => (total > 0 ? (size / scale / total) * 100 : 100 / nodes.length));
}

/** Capture visible sibling ratios without discarding the space reserved for hidden nodes. */
export function capturePaneSizes(
    snapshot: LayoutSnapshot,
    id: string,
    ids: readonly string[],
    sizes: readonly number[],
    extent: number
): LayoutSnapshot | null {
    if (
        !ids.length ||
        ids.length !== sizes.length ||
        new Set(ids).size !== ids.length ||
        sizes.some((size) => !Number.isFinite(size) || size <= 0 || size > 100) ||
        !Number.isFinite(extent) ||
        extent <= 0
    )
        return null;
    const draft = parseLayoutSnapshot(snapshot);
    if (!draft) return null;
    const split = findLayoutNode(draft.root, id);
    if (split?.kind !== 'split') return null;
    const visible = split.children.filter((child) => !child.hidden && child.size.unit !== 'collapsed');
    if (visible.length !== ids.length || visible.some((child, index) => child.id !== ids[index]))
        return null;
    const original = panePercentages(split.children, extent);
    const budget = original.reduce(
        (sum, value, index) => sum + (ids.includes(split.children[index].id) ? value : 0),
        0
    );
    const total = sizes.reduce((sum, size) => sum + size, 0);
    let changed = false;
    split.children.forEach((child, index) => {
        const slot = ids.indexOf(child.id);
        const value = slot < 0 ? original[index] : (sizes[slot] / total) * budget;
        const previous = child.size.unit === 'collapsed' ? child.size.restore : child.size;
        if (previous.unit !== 'percent' || Math.abs(previous.value - value) > 0.01) changed = true;
        const size = { unit: 'percent' as const, value };
        child.size = child.size.unit === 'collapsed' ? { unit: 'collapsed', restore: size } : size;
    });
    return changed ? parseLayoutSnapshot(draft) : snapshot;
}
