import { resourceURI, validResourceRef, validResourceProjection, validResourceRelation, resourceRelationKey,
    type ResourceRef, type ResourceProjection, type ResourceRelation } from "@milo-platform/plugin-ui/resource";

// Trusted Workbench contract only; no plugin capability or agent tool.
export const aiContextVersion = 1;
export const aiContextLimits = Object.freeze({ depth: 2, nodes: 32, edges: 64, minBytes: 1024, bytes: 12000 });
export type AIContextRequest = {
    version: 1; seed: ResourceRef; depth: number; direction: "incoming" | "outgoing" | "both";
    maxNodes: number; maxEdges: number; maxBytes: number;
};
export type AIContextResult = {
    version: 1; seed: ResourceRef;
    nodes: { resource: ResourceProjection; depth: number }[];
    edges: ResourceRelation[];
    truncated: boolean; incomplete: boolean; incomingIndexed: boolean;
};

const record = (v: unknown): v is Record<string, unknown> => !!v && typeof v === "object" && !Array.isArray(v);
const exact = (v: Record<string, unknown>, keys: string[]) =>
    Object.keys(v).length === keys.length && keys.every(k => Object.hasOwn(v, k));
const integer = (v: unknown, min: number, max: number): v is number =>
    typeof v === "number" && Number.isInteger(v) && v >= min && v <= max;
const ref = (v: unknown): v is ResourceRef => record(v) && exact(v, ["owner", "type", "id"]) && validResourceRef(v);

export function validAIContextRequest(v: unknown): v is AIContextRequest {
    return record(v) && exact(v, ["version", "seed", "depth", "direction", "maxNodes", "maxEdges", "maxBytes"]) &&
        v.version === aiContextVersion && ref(v.seed) && integer(v.depth, 0, aiContextLimits.depth) &&
        (v.direction === "incoming" || v.direction === "outgoing" || v.direction === "both") &&
        integer(v.maxNodes, 1, aiContextLimits.nodes) && integer(v.maxEdges, 1, aiContextLimits.edges) &&
        integer(v.maxBytes, aiContextLimits.minBytes, aiContextLimits.bytes);
}

/** Parse the actual host JSON, never reserialize it to measure its byte budget.
 * Validation is not authorization and titles must remain untrusted data. */
export function parseAIContext(raw: string, q: AIContextRequest): AIContextResult | undefined {
    if (!validAIContextRequest(q) || typeof raw !== "string" ||
        new TextEncoder().encode(raw).length > q.maxBytes) return;
    let v: unknown;
    try { v = JSON.parse(raw); } catch { return; }
    if (!record(v) || !exact(v, ["version", "seed", "nodes", "edges", "truncated", "incomplete", "incomingIndexed"]) ||
        v.version !== q.version || !ref(v.seed) || resourceURI(v.seed) !== resourceURI(q.seed) ||
        typeof v.truncated !== "boolean" || typeof v.incomplete !== "boolean" ||
        v.incomingIndexed !== (q.direction !== "outgoing") ||
        !Array.isArray(v.nodes) || !v.nodes.length || v.nodes.length > q.maxNodes ||
        !Array.isArray(v.edges) || v.edges.length > q.maxEdges || (q.depth === 0 && v.edges.length)) return;
    const seed = resourceURI(q.seed), depths = new Map<string, number>();
    for (const n of v.nodes) {
        if (!record(n) || !exact(n, ["resource", "depth"]) || !validResourceProjection(n.resource) ||
            !integer(n.depth, 0, q.depth)) return;
        const id = resourceURI(n.resource.ref);
        if (depths.has(id) || (n.depth === 0) !== (id === seed) || (!depths.size && id !== seed)) return;
        depths.set(id, n.depth);
    }
    const seen = new Set<string>(), reached = new Set([seed]);
    for (const e of v.edges) {
        if (!validResourceRelation(e)) return;
        const sourceID = resourceURI(e.source), targetID = resourceURI(e.target);
        const source = depths.get(sourceID), target = depths.get(targetID), key = resourceRelationKey(e);
        if (source === undefined || target === undefined || seen.has(key) ||
            !((q.direction !== "incoming" && source < q.depth) ||
              (q.direction !== "outgoing" && target < q.depth))) return;
        seen.add(key);
        if (q.direction !== "incoming" && target === source + 1) reached.add(targetID);
        if (q.direction !== "outgoing" && source === target + 1) reached.add(sourceID);
    }
    if (reached.size !== depths.size) return;
    return v as unknown as AIContextResult;
}
