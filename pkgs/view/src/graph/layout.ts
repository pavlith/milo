import type { GraphNode, GraphPoint } from "./types.ts";

export const nodeWidth = 156;
export const nodeHeight = 62;
export const columnGap = 60;
export const rowGap = 22;
const padding = 24;

// Deterministic layered layout; depth is supplied by the caller, not computed
// from domain edges. Within each layer preserve the caller's node order.
export function graphLayout(nodes: readonly GraphNode[]) {
    const layers = new Map<number, GraphNode[]>();
    const positions: Record<string, GraphPoint> = Object.create(null);
    const seen = new Set<string>();
    for (const node of nodes) {
        if (seen.has(node.id) || !Number.isSafeInteger(node.depth) || node.depth < 0) continue;
        seen.add(node.id);
        const layer = layers.get(node.depth) ?? [];
        layer.push(node);
        layers.set(node.depth, layer);
    }
    const ordered = [...layers.entries()].sort(([a], [b]) => a - b);
    const maxRows = Math.max(1, ...ordered.map(([, layer]) => layer.length));
    const height = maxRows * nodeHeight + (maxRows - 1) * rowGap + 2 * padding;
    const width = Math.max(1, ordered.length) * nodeWidth + Math.max(0, ordered.length - 1) * columnGap + 2 * padding;
    ordered.forEach(([, layer], column) => {
        const layerHeight = layer.length * nodeHeight + (layer.length - 1) * rowGap;
        layer.forEach((node, row) => {
            positions[node.id] = { x: padding + column * (nodeWidth + columnGap), y: (height - layerHeight) / 2 + row * (nodeHeight + rowGap) };
        });
    });
    return { positions, width, height };
}

export function groupColor(group = "") {
    let hash = 0;
    for (const char of group) hash = (Math.imul(hash, 31) + char.charCodeAt(0)) >>> 0;
    return hash % 5 + 1;
}

// Clip edges to node boundaries, including after arbitrary node dragging.
export function edgeEndpoints(source: GraphPoint, target: GraphPoint) {
    const a = { x: source.x + nodeWidth / 2, y: source.y + nodeHeight / 2 };
    const b = { x: target.x + nodeWidth / 2, y: target.y + nodeHeight / 2 };
    const dx = b.x - a.x, dy = b.y - a.y;
    if (!dx && !dy) return { start: a, end: b };
    const scale = Math.min(dx ? nodeWidth / 2 / Math.abs(dx) : Infinity, dy ? nodeHeight / 2 / Math.abs(dy) : Infinity);
    // Overlapping nodes should not reverse the arrow.
    const inset = Math.min(scale, .45);
    return { start: { x: a.x + dx * inset, y: a.y + dy * inset }, end: { x: b.x - dx * inset, y: b.y - dy * inset } };
}


// Reconcile an incremental graph without moving any surviving node. Only
// newly introduced nodes are placed, below occupied slots if necessary.
export function extendGraphPositions(nodes: readonly GraphNode[], previous: Readonly<Record<string, GraphPoint>>) {
    const initial = graphLayout(nodes).positions;
    const positions: Record<string, GraphPoint> = Object.create(null);
    const occupied: GraphPoint[] = [];
    for (const id of Object.keys(initial)) {
        if (!Object.hasOwn(previous, id)) continue;
        const point = previous[id];
        if (!Number.isFinite(point.x) || !Number.isFinite(point.y)) continue;
        positions[id] = point;
        occupied.push(point);
    }
    for (const id of Object.keys(initial)) {
        if (Object.hasOwn(positions, id)) continue;
        const point = { ...initial[id] };
        // At most one occupied rectangle per iteration is passed vertically.
        for (;;) {
            const overlaps = occupied.filter(other => point.x < other.x + nodeWidth + rowGap &&
                point.x + nodeWidth + rowGap > other.x && point.y < other.y + nodeHeight + rowGap &&
                point.y + nodeHeight + rowGap > other.y);
            if (!overlaps.length) break;
            point.y = Math.max(...overlaps.map(other => other.y + nodeHeight + rowGap));
        }
        positions[id] = point;
        occupied.push(point);
    }
    return positions;
}
