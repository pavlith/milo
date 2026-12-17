import { findLayoutNode, parseLayoutSnapshot } from './model';
import type { ExpandedSize, LayoutRegion, LayoutSnapshot } from './model';

/** Logical shell only: editor topology and measured PaneForge sizes are not captured yet. */
export function createWorkbenchLayout(): LayoutSnapshot {
    const flex: ExpandedSize = { unit: 'flex', value: 1 };
    const region = (id: string, hidden: boolean, size: ExpandedSize): LayoutRegion =>
        ({ kind: 'region', id, hidden, size });
    return {
        version: 1,
        root: {
            kind: 'split', id: 'workbench', direction: 'horizontal', hidden: false, size: flex,
            children: [
                region('primary-sidebar', false, { unit: 'percent', value: 22 }),
                {
                    kind: 'split', id: 'main', direction: 'vertical', hidden: false, size: flex,
                    children: [
                        region('editor', false, flex),
                        region('bottom-panel', true, { unit: 'percent', value: 25 }),
                    ],
                },
                region('secondary-sidebar', true, { unit: 'percent', value: 22 }),
            ],
        },
        activeRegion: 'editor',
    };
}

/** Preserve the old snapshot on rejection; clear focus if a hidden ancestor obscures it. */
export function changeVisibility(snapshot: LayoutSnapshot, id: string, hidden: boolean): LayoutSnapshot | null {
    const draft = parseLayoutSnapshot(snapshot);
    if (!draft) return null;
    const node = findLayoutNode(draft.root, id);
    if (!node) return null;
    if (node.hidden === hidden) return snapshot;
    node.hidden = hidden;
    const next = parseLayoutSnapshot(draft);
    if (next || !hidden || draft.activeRegion === undefined) return next;
    delete draft.activeRegion;
    return parseLayoutSnapshot(draft);
}

/** Reorder siblings without changing IDs, sizes, or the topology of their descendants. */
export function reorderLayoutChildren(snapshot: LayoutSnapshot, id: string, order: readonly string[]): LayoutSnapshot | null {
    const draft = parseLayoutSnapshot(snapshot);
    if (!draft) return null;
    const parent = findLayoutNode(draft.root, id);
    if (parent?.kind !== 'split' || order.length !== parent.children.length || new Set(order).size !== order.length) return null;
    const byId = new Map(parent.children.map((child) => [child.id, child]));
    const children = order.map((child) => byId.get(child));
    if (children.some((child) => child === undefined)) return null;
    if (parent.children.every((child, index) => child.id === order[index])) return snapshot;
    parent.children = children.map((child) => child!);
    return parseLayoutSnapshot(draft);
}
