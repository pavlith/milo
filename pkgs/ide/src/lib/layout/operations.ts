import { findLayoutNode, parseLayoutSnapshot } from './model';
import type { ExpandedSize, LayoutNode, LayoutRegion, LayoutSplit, LayoutSnapshot } from './model';

/** Default canonical shell; editor membership is projected from the editor runtime. */
export function createWorkbenchLayout(): LayoutSnapshot {
    const flex: ExpandedSize = { unit: 'flex', value: 1 };
    const region = (id: string, hidden: boolean, size: ExpandedSize): LayoutRegion => ({
        kind: 'region',
        id,
        hidden,
        size,
    });
    return {
        version: 1,
        root: {
            kind: 'split',
            id: 'workbench',
            direction: 'horizontal',
            hidden: false,
            size: flex,
            children: [
                region('primary-sidebar', false, { unit: 'percent', value: 20 }),
                {
                    kind: 'split',
                    id: 'main',
                    direction: 'vertical',
                    hidden: false,
                    size: flex,
                    children: [
                        region('editor', false, flex),
                        region('bottom-panel', true, { unit: 'percent', value: 26 }),
                    ],
                },
                region('secondary-sidebar', true, { unit: 'percent', value: 22 }),
            ],
        },
        activeRegion: 'editor',
    };
}

/** Preserve the old snapshot on rejection; clear focus if a hidden ancestor obscures it. */
export function changeVisibility(
    snapshot: LayoutSnapshot,
    id: string,
    hidden: boolean
): LayoutSnapshot | null {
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
export function reorderLayoutChildren(
    snapshot: LayoutSnapshot,
    id: string,
    order: readonly string[]
): LayoutSnapshot | null {
    const draft = parseLayoutSnapshot(snapshot);
    if (!draft) return null;
    const parent = findLayoutNode(draft.root, id);
    if (
        parent?.kind !== 'split' ||
        order.length !== parent.children.length ||
        new Set(order).size !== order.length
    )
        return null;
    const byId = new Map(parent.children.map((child) => [child.id, child]));
    const children = order.map((child) => byId.get(child));
    if (children.some((child) => child === undefined)) return null;
    if (parent.children.every((child, index) => child.id === order[index])) return snapshot;
    parent.children = children.map((child) => child!);
    return parseLayoutSnapshot(draft);
}

/** Validate an edited tree, dropping focus only if the new tree obscures it. */
function validateEdit(draft: LayoutSnapshot): LayoutSnapshot | null {
    const next = parseLayoutSnapshot(draft);
    if (next || draft.activeRegion === undefined) return next;
    delete draft.activeRegion;
    return parseLayoutSnapshot(draft);
}

export function changeCollapsed(
    snapshot: LayoutSnapshot,
    id: string,
    collapsed: boolean
): LayoutSnapshot | null {
    const draft = parseLayoutSnapshot(snapshot);
    if (!draft || draft.root.id === id) return null;
    const node = findLayoutNode(draft.root, id);
    if (!node) return null;
    if (collapsed) {
        if (node.size.unit === 'collapsed') return snapshot;
        node.size = { unit: 'collapsed', restore: node.size };
    } else {
        if (node.size.unit !== 'collapsed') return snapshot;
        node.size = node.size.restore;
    }
    return validateEdit(draft);
}

/** A resize of a collapsed node updates its eventual expanded size, not visibility. */
export function changeSize(
    snapshot: LayoutSnapshot,
    id: string,
    size: ExpandedSize
): LayoutSnapshot | null {
    const draft = parseLayoutSnapshot(snapshot);
    if (
        !draft ||
        draft.root.id === id ||
        !size ||
        (size.unit !== 'percent' && size.unit !== 'px' && size.unit !== 'flex')
    )
        return null;
    const node = findLayoutNode(draft.root, id);
    if (!node) return null;
    const nextSize: ExpandedSize = { unit: size.unit, value: size.value };
    const previous = node.size.unit === 'collapsed' ? node.size.restore : node.size;
    if (previous.unit === nextSize.unit && previous.value === nextSize.value) return snapshot;
    node.size = node.size.unit === 'collapsed' ? { unit: 'collapsed', restore: nextSize } : nextSize;
    return parseLayoutSnapshot(draft);
}

/** Logical focus, not a DOM focus request. Hidden or collapsed descendants are rejected. */
export function focusRegion(snapshot: LayoutSnapshot, id: string): LayoutSnapshot | null {
    const draft = parseLayoutSnapshot(snapshot);
    if (!draft || typeof id !== 'string') return null;
    if (draft.activeRegion === id) return snapshot;
    draft.activeRegion = id;
    return parseLayoutSnapshot(draft);
}

function parentOf(root: LayoutNode, id: string): LayoutSplit | undefined {
    if (root.kind !== 'split') return;
    if (root.children.some((child) => child.id === id)) return root;
    for (const child of root.children) {
        const parent = parentOf(child, id);
        if (parent) return parent;
    }
}

/** Move an existing node into a split. Index is in the destination after removal.
 * Reject moves that would leave a unary split; topology normalization belongs to the renderer migration.
 */
export function moveLayoutNode(
    snapshot: LayoutSnapshot,
    id: string,
    targetId: string,
    index: number
): LayoutSnapshot | null {
    const draft = parseLayoutSnapshot(snapshot);
    if (!draft || !Number.isSafeInteger(index) || index < 0) return null;
    const source = parentOf(draft.root, id);
    const target = findLayoutNode(draft.root, targetId);
    const node = findLayoutNode(draft.root, id);
    if (!source || target?.kind !== 'split' || !node || findLayoutNode(node, targetId)) return null;
    if (source !== target && source.children.length <= 2) return null;
    const oldIndex = source.children.findIndex((child) => child.id === id);
    const maxIndex = target.children.length - (source === target ? 1 : 0);
    if (index > maxIndex) return null;
    if (source === target && oldIndex === index) return snapshot;
    source.children.splice(oldIndex, 1);
    target.children.splice(index, 0, node);
    return validateEdit(draft);
}
