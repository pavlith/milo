/** Serializable layout topology. No DOM, Svelte, PaneForge or editor ownership. */
export type LayoutDirection = 'horizontal' | 'vertical';
export type ExpandedSize = { unit: 'percent' | 'px' | 'flex'; value: number };
export type LayoutSize = ExpandedSize | { unit: 'collapsed'; restore: ExpandedSize };
interface LayoutBase {
    id: string;
    size: LayoutSize;
    hidden: boolean;
}
export interface LayoutRegion extends LayoutBase {
    kind: 'region';
}
export interface LayoutSplit extends LayoutBase {
    kind: 'split';
    direction: LayoutDirection;
    children: LayoutNode[];
}
export type LayoutNode = LayoutRegion | LayoutSplit;
export interface LayoutSnapshot {
    version: 1;
    root: LayoutNode;
    activeRegion?: string;
}

const MAX_DEPTH = 32;
const MAX_NODES = 1024;
const record = (value: unknown): value is Record<string, unknown> =>
    typeof value === 'object' && value !== null && !Array.isArray(value);

function expandedSize(value: unknown): ExpandedSize | null {
    if (!record(value)) return null;
    const { unit, value: n } = value;
    if (unit !== 'percent' && unit !== 'px' && unit !== 'flex') return null;
    if (typeof n !== 'number' || !Number.isFinite(n) || n <= 0) return null;
    if (unit === 'percent' && n > 100) return null;
    return { unit, value: n };
}

function layoutSize(value: unknown): LayoutSize | null {
    if (record(value) && value.unit === 'collapsed') {
        const restore = expandedSize(value.restore);
        return restore && { unit: 'collapsed', restore };
    }
    return expandedSize(value);
}

/** Validate untrusted host data and return an independent canonical snapshot. */
export function parseLayoutSnapshot(value: unknown): LayoutSnapshot | null {
    if (!record(value) || value.version !== 1) return null;
    const ids = new Set<string>();
    const availableRegions = new Set<string>();
    function visit(input: unknown, depth: number, ancestorVisible: boolean): LayoutNode | null {
        if (depth > MAX_DEPTH || ids.size >= MAX_NODES || !record(input)) return null;
        const { id, kind, hidden } = input;
        if (typeof id !== 'string' || !id.trim() || id !== id.trim() || ids.has(id)) return null;
        if (typeof hidden !== 'boolean') return null;
        const size = layoutSize(input.size);
        if (!size) return null;
        ids.add(id);
        const visible = ancestorVisible && !hidden && size.unit !== 'collapsed';
        if (kind === 'region') {
            if (visible) availableRegions.add(id);
            return { kind, id, size, hidden };
        }
        if (kind !== 'split' || (input.direction !== 'horizontal' && input.direction !== 'vertical')) return null;
        if (!Array.isArray(input.children) || input.children.length < 2) return null;
        const children: LayoutNode[] = [];
        for (const child of input.children) {
            const parsed = visit(child, depth + 1, visible);
            if (!parsed) return null;
            children.push(parsed);
        }
        return { kind, id, size, hidden, direction: input.direction, children };
    }
    const root = visit(value.root, 0, true);
    if (!root || !availableRegions.size) return null;
    if (value.activeRegion !== undefined) {
        if (typeof value.activeRegion !== 'string' || !availableRegions.has(value.activeRegion)) return null;
        return { version: 1, root, activeRegion: value.activeRegion };
    }
    return { version: 1, root };
}

export function findLayoutNode(root: LayoutNode, id: string): LayoutNode | undefined {
    if (root.id === id) return root;
    if (root.kind === 'split') {
        for (const child of root.children) {
            const match = findLayoutNode(child, id);
            if (match) return match;
        }
    }
}
