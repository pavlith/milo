import { resourceURI, validResourceRef, validResourceProjection, type ResourceProjection, type ResourceRef } from "@milo-platform/plugin-ui/resource";
import type { LiveResourcePresentation } from "@milo-platform/plugin-ui/integrations";
import type { GraphNode, GraphEdge } from "@milo-platform/view/graph";

export type KnowledgeGraphResult = {
    seed: ResourceRef;
    nodes: { resource: ResourceProjection; depth: number }[];
    edges: { source: ResourceRef; target: ResourceRef; kind: string }[];
    truncated: boolean;
    incomplete: boolean;
    incomingIndexed: boolean;
};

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
        if (!object(edge) || !validResourceRef(edge.source) || !validResourceRef(edge.target) ||
            typeof edge.kind !== "string" || !/^[a-z][a-z0-9-]{0,63}$/.test(edge.kind)) throw Error("Invalid graph edge");
        const source = resourceURI(edge.source), target = resourceURI(edge.target);
        const key = JSON.stringify([source, target, edge.kind]);
        if (source === target || !ids.has(source) || !ids.has(target) || keys.has(key)) throw Error("Invalid graph endpoints");
        keys.add(key);
    }
    return value as unknown as KnowledgeGraphResult;
}

export type TypePresentation = { title: { en: string; ru?: string }; icon?: string };
export function graphNodes(graph: KnowledgeGraphResult, presentation: ReadonlyMap<string, TypePresentation>, locale: string, live: ReadonlyMap<string, LiveResourcePresentation> = new Map()): GraphNode[] {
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
export function graphEdges(graph: KnowledgeGraphResult): GraphEdge[] {
    return graph.edges.map(edge => ({ source: resourceURI(edge.source), target: resourceURI(edge.target), kind: edge.kind }));
}

export type GraphNeighbor = { id: string; title: string; kind: string };

// Only describe edges actually returned by the bounded graph query.
export function graphNeighbors(graph: KnowledgeGraphResult, selected: string): { incoming: GraphNeighbor[]; outgoing: GraphNeighbor[] } {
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
