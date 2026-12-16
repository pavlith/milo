import { resourceURI, validResourceRef, validResourceProjection, validResourceRelation, resourceRelationKey, type ResourceRelation, type ResourceProjection, type ResourceRef } from "@milo-platform/plugin-ui/resource";
import type { LiveResourcePresentation } from "@milo-platform/plugin-ui/integrations";
import type { GraphNode, GraphEdge } from "@milo-platform/view/graph";
import { relationLabel, type RelationPresentation } from "./relation-presentation.ts";

export type GraphProjection = {
    seed?: ResourceRef;
    nodes: { resource: ResourceProjection; depth: number }[];
    edges: ResourceRelation[];
    truncated: boolean;
    incomplete: boolean;
    incomingIndexed: boolean;
};

export type KnowledgeGraphResult = GraphProjection & { seed: ResourceRef };

function object(value: unknown): value is Record<string, unknown> {
    return !!value && typeof value === "object" && !Array.isArray(value);
}

export function parseGraph(value: unknown, seed: string): KnowledgeGraphResult {
    if (!object(value) || !validResourceRef(value.seed) || resourceURI(value.seed) !== seed ||
        !Array.isArray(value.nodes) || value.nodes.length < 1 || value.nodes.length > 128 ||
        !Array.isArray(value.edges) || value.edges.length > 256 ||
        typeof value.truncated !== "boolean" || typeof value.incomplete !== "boolean" || typeof value.incomingIndexed !== "boolean") {
        throw Error("Invalid graph");
    }
    const ids = new Set<string>();
    for (const node of value.nodes) {
        if (!object(node) || !validResourceProjection(node.resource) || typeof node.depth !== "number" ||
            !Number.isInteger(node.depth) || node.depth < 0 || node.depth > 4) throw Error("Invalid graph node");
        const id = resourceURI(node.resource.ref);
        if (ids.has(id) || (node.depth === 0) !== (id === seed)) throw Error("Invalid graph identity");
        ids.add(id);
    }
    if (!ids.has(seed)) throw Error("Missing graph seed");
    const keys = new Set<string>();
    for (const edge of value.edges) {
        if (!validResourceRelation(edge)) throw Error("Invalid graph edge");
        const source = resourceURI(edge.source), target = resourceURI(edge.target);
        const key = resourceRelationKey(edge);
        if (!ids.has(source) || !ids.has(target) || keys.has(key)) throw Error("Invalid graph endpoints");
        keys.add(key);
    }
    return value as unknown as KnowledgeGraphResult;
}

export type TypePresentation = { title: { en: string; ru?: string }; icon?: string };
export function graphNodes(graph: GraphProjection, presentation: ReadonlyMap<string, TypePresentation>, locale: string, live: ReadonlyMap<string, LiveResourcePresentation> = new Map()): GraphNode[] {
    return graph.nodes.map(({resource,depth}) => {
        const group = resource.ref.owner + "/" + resource.ref.type;
        const meta = presentation.get(group);
        const id = resourceURI(resource.ref);
        const current = live.get(id);
        const unavailable = current && current.status !== "available";
        const detail = current?.typeTitle?.[locale === "ru" ? "ru" : "en"] ||
            (locale === "ru" ? meta?.title.ru : undefined) || meta?.title.en || resource.ref.type;
        const status = current?.status === "missing" ? (locale === "ru" ? "Ресурс отсутствует" : "Resource missing") :
            current?.status === "unavailable" ? (locale === "ru" ? "Ресурс недоступен" : "Resource unavailable") : undefined;
        return { id, label: unavailable ? resource.ref.id : current?.title || resource.title, depth, group,
            detail, icon: current?.icon ?? meta?.icon, status };
    });
}
export function graphEdges(graph: GraphProjection, presentation: ReadonlyMap<string, RelationPresentation> = new Map(), locale = "en"): GraphEdge[] {
    return graph.edges.map(edge => {
        const label = relationLabel(presentation, edge.source.owner, edge.kind, "outgoing", locale);
        return { source: resourceURI(edge.source), target: resourceURI(edge.target), kind: edge.kind,
            ...(label !== edge.kind ? { label } : {}) };
    });
}

export type GraphNeighbor = { id: string; title: string; kind: string };

// Only describe edges actually returned by the bounded graph query.
export function graphNeighbors(graph: GraphProjection, selected: string): { incoming: GraphNeighbor[]; outgoing: GraphNeighbor[] } {
    const titles = new Map(graph.nodes.map(({ resource }) => [resourceURI(resource.ref), resource.title]));
    const incoming: GraphNeighbor[] = [], outgoing: GraphNeighbor[] = [];
    if (!titles.has(selected)) return { incoming, outgoing };
    for (const edge of graph.edges) {
        const source = resourceURI(edge.source), target = resourceURI(edge.target);
        if (source === selected && titles.has(target)) outgoing.push({ id: target, title: titles.get(target)!, kind: edge.kind });
        if (target === selected && titles.has(source)) incoming.push({ id: source, title: titles.get(source)!, kind: edge.kind });
    }
    return { incoming, outgoing };
}


export type GraphDirection = "both" | "incoming" | "outgoing";
export const maxLocalNodes = 128;
export const maxLocalEdges = 256;
export const maxExpansions = 16;
export type GraphExpansions = ReadonlyMap<string, KnowledgeGraphResult>;

// Compose independent bounded one-hop snapshots. A collapsed expansion removes
// only its contribution; shared nodes/edges survive through other reachable
// expansions. Never mix conflicting revisions of the same resource.
export function composeGraph(base: KnowledgeGraphResult, expansions: GraphExpansions): {
    graph: KnowledgeGraphResult;
    expansions: Map<string, KnowledgeGraphResult>;
} {
    const nodes = new Map(base.nodes.map(node => [resourceURI(node.resource.ref), { ...node }]));
    const edgeKey = resourceRelationKey;
    const edges = new Map(base.edges.map(edge => [edgeKey(edge), edge]));
    let truncated = base.truncated, incomplete = base.incomplete, incomingIndexed = base.incomingIndexed;
    const pending = new Map(expansions);
    const applied = new Map<string, KnowledgeGraphResult>();
    // A later expansion may keep an earlier anchor reachable after collapse.
    for (let progress = true; pending.size && progress;) {
        progress = false;
        for (const [anchor, branch] of pending) {
            const parent = nodes.get(anchor);
            if (!parent) continue;
            pending.delete(anchor);
            progress = true;
            if (applied.size >= maxExpansions) { truncated = true; continue; }
            applied.set(anchor, branch);
            const branchNodes = new Map(branch.nodes.map(node => [resourceURI(node.resource.ref), node]));
            const root = branchNodes.get(anchor);
            if (resourceURI(branch.seed) !== anchor || !root || root.depth !== 0 ||
                root.resource.revision !== parent.resource.revision) {
                incomplete = true;
                continue;
            }
            truncated ||= branch.truncated;
            incomplete ||= branch.incomplete;
            incomingIndexed ||= branch.incomingIndexed;
            for (const edge of branch.edges) {
                const source = resourceURI(edge.source), target = resourceURI(edge.target);
                if (source !== anchor && target !== anchor) { incomplete = true; continue; }
                const id = source === anchor ? target : source;
                const neighbor = branchNodes.get(id);
                if (!neighbor || neighbor.depth !== 1 || id === anchor) { incomplete = true; continue; }
                const existing = nodes.get(id);
                if (existing && existing.resource.revision !== neighbor.resource.revision) {
                    incomplete = true;
                    continue;
                }
                const key = edgeKey(edge);
                if (edges.has(key)) continue;
                if (edges.size >= maxLocalEdges || (!existing && nodes.size >= maxLocalNodes)) {
                    truncated = true;
                    continue;
                }
                if (!existing) nodes.set(id, { resource: neighbor.resource, depth: parent.depth + 1 });
                edges.set(key, edge);
            }
        }
    }

    // Display layers reflect minimum undirected hop distance from the original
    // seed. Edge direction itself is never changed.
    const adjacency = new Map<string, string[]>();
    for (const edge of edges.values()) {
        const a = resourceURI(edge.source), b = resourceURI(edge.target);
        for (const [from, to] of [[a, b], [b, a]]) {
            const list = adjacency.get(from) ?? [];
            list.push(to);
            adjacency.set(from, list);
        }
    }
    const root = resourceURI(base.seed);
    const distances = new Map([[root, 0]]);
    const queue = [root];
    for (let i = 0; i < queue.length; i++) {
        const id = queue[i];
        for (const neighbor of adjacency.get(id) ?? []) {
            if (distances.has(neighbor)) continue;
            distances.set(neighbor, distances.get(id)! + 1);
            queue.push(neighbor);
        }
    }
    return {
        graph: { ...base, nodes: [...nodes].map(([id, node]) => ({ ...node, depth: distances.get(id) ?? node.depth })),
            edges: [...edges.values()], truncated, incomplete, incomingIndexed },
        expansions: applied,
    };
}


export type GlobalGraphPage = { graph: GraphProjection; next: string };
export const maxGlobalPageNodes = 24;
export const maxGlobalPageEdges = 8;

// No synthetic root or invented edges: layout columns group real resources
// by owner, independently of the local graph's hop-depth semantics.
export function parseGlobalGraph(value: unknown, after: string): GlobalGraphPage {
    if (!object(value) || !Array.isArray(value.nodes) || value.nodes.length > maxGlobalPageNodes ||
        !Array.isArray(value.edges) || value.edges.length > maxGlobalPageEdges ||
        typeof value.incomplete !== "boolean" || typeof value.next !== "string" ||
        value.next.length > 41 || (value.next !== "" && (!/^(?:-1|0|[1-9][0-9]*):(?:-1|0|[1-9][0-9]*)$/.test(value.next) ||
            value.next === "-1:-1" || value.next === after))) throw Error("Invalid global graph");
    const resources: ResourceProjection[] = [];
    const ids = new Set<string>();
    for (const resource of value.nodes) {
        if (!validResourceProjection(resource)) throw Error("Invalid global node");
        const id = resourceURI(resource.ref);
        if (ids.has(id)) throw Error("Duplicate global node");
        ids.add(id);
        resources.push(resource);
    }
    const edges: ResourceRelation[] = [], keys = new Set<string>();
    for (const edge of value.edges) {
        if (!validResourceRelation(edge) || !ids.has(resourceURI(edge.source)) || !ids.has(resourceURI(edge.target)))
            throw Error("Invalid global edge");
        const key = resourceRelationKey(edge);
        if (keys.has(key)) throw Error("Duplicate global edge");
        keys.add(key);
        edges.push(edge);
    }
    const owners = [...new Set(resources.map(resource => resource.ref.owner))].sort();
    const nodes = resources.map(resource => ({ resource, depth: owners.indexOf(resource.ref.owner) + 1 }));
    return { graph: { nodes, edges, truncated: false, incomplete: value.incomplete, incomingIndexed: true }, next: value.next };
}
