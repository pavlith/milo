export type GraphNode = {
    id: string;
    label: string;
    detail?: string;
    icon?: string;
    group?: string;
    /** Optional caller-localized status; a node remains selectable. */
    status?: string;
    depth: number;
};
export type GraphEdge = { source: string; target: string; kind: string; label?: string };
export type GraphPoint = { x: number; y: number };
export type GraphLabels = {
    canvas: string;
    zoomIn: string;
    zoomOut: string;
    fit: string;
    pan: string;
};


// Optional in-memory state owned by the caller, independent of domain nodes.
export type GraphCanvasState = {
    positions: Readonly<Record<string, GraphPoint>>;
    viewport: GraphPoint & { scale: number };
};
