import { resourceURI, type ResourceRef } from "@milo-platform/plugin-ui/resource";
import type { LiveResourcePresentation } from "@milo-platform/plugin-ui/integrations";
import type { KnowledgeGraphResult, TypePresentation } from "./graph-data";
import { relationLabel, type RelationPresentation } from "./relation-presentation.ts";

export type FilterGroup = "providers" | "types" | "relations";
export type GraphFilters = {
    providers: readonly string[];
    types: readonly string[];
    relations: readonly string[];
    hideUnavailable: boolean;
    hideIsolated: boolean;
    highlightSelected: boolean;
};
export type FilterOption = { id: string; label: string; count: number };
export type FilterOptions = Record<FilterGroup, FilterOption[]>;
export const defaultGraphFilters = (): GraphFilters => ({
    providers: [], types: [], relations: [], hideUnavailable: false,
    hideIsolated: false, highlightSelected: false,
});
export const resourceTypeKey = (ref: ResourceRef) => ref.owner + "/" + ref.type;
// Predicate semantics belong to the source owner, not the global string.
export const relationTypeKey = (owner: string, kind: string) => owner + "/" + kind;
export function graphFilterCount(filters: GraphFilters): number {
    return filters.providers.length + filters.types.length + filters.relations.length +
        Number(filters.hideUnavailable) + Number(filters.hideIsolated) + Number(filters.highlightSelected);
}
export function toggleGraphFilter(filters: GraphFilters, group: FilterGroup, id: string): GraphFilters {
    const excluded = new Set(filters[group]);
    if (excluded.has(id)) excluded.delete(id); else excluded.add(id);
    return { ...filters, [group]: [...excluded] };
}
type Localized = { en: string; ru?: string };
function label(value: Localized | undefined, locale: string, fallback: string) {
    return (locale === "ru" ? value?.ru : undefined) || value?.en || fallback;
}

// Facets come from the complete loaded graph, never the filtered projection.
// Counts therefore remain stable and an excluded facet can always be restored.
export function graphFilterOptions(
    graph: KnowledgeGraphResult,
    types: ReadonlyMap<string, TypePresentation>,
    providers: ReadonlyMap<string, Localized>,
    locale: string,
    live: ReadonlyMap<string, LiveResourcePresentation> = new Map(),
    relations: ReadonlyMap<string, RelationPresentation> = new Map(),
): FilterOptions {
    const maps = { providers: new Map<string, FilterOption>(), types: new Map<string, FilterOption>(), relations: new Map<string, FilterOption>() };
    function add(group: FilterGroup, id: string, name: string) {
        const previous = maps[group].get(id);
        if (previous) previous.count++;
        else maps[group].set(id, { id, label: name, count: 1 });
    }
    const ownerLabel = (owner: string) => label(providers.get(owner), locale, owner);
    for (const { resource } of graph.nodes) {
        const ref = resource.ref, key = resourceTypeKey(ref);
        add("providers", ref.owner, ownerLabel(ref.owner));
        const title = live.get(resourceURI(ref))?.typeTitle ?? types.get(key)?.title;
        add("types", key, label(title, locale, ref.type) + " · " + ownerLabel(ref.owner));
    }
    for (const edge of graph.edges) {
        const key = relationTypeKey(edge.source.owner, edge.kind);
        const title = relationLabel(relations, edge.source.owner, edge.kind, "outgoing", locale);
        add("relations", key, title + (title !== edge.kind ? " (" + edge.kind + ")" : "") + " · " + ownerLabel(edge.source.owner));
    }
    const sorted = (group: FilterGroup) => [...maps[group].values()].sort((a,b) =>
        a.label.localeCompare(b.label, locale) || a.id.localeCompare(b.id));
    return { providers: sorted("providers"), types: sorted("types"), relations: sorted("relations") };
}

export function pruneGraphFilters(filters: GraphFilters, options: FilterOptions): GraphFilters {
    const next = { ...filters };
    for (const group of ["providers", "types", "relations"] as const) {
        const ids = new Set(options[group].map(option => option.id));
        next[group] = filters[group].filter(id => ids.has(id));
    }
    return next;
}

// The seed is deliberately retained as an orientation anchor, even when its
// owner/type/status is excluded. No hidden node is bypassed by a synthetic edge.
export function filterGraph(
    graph: KnowledgeGraphResult,
    filters: GraphFilters,
    live: ReadonlyMap<string, LiveResourcePresentation>,
): KnowledgeGraphResult {
    const seed = resourceURI(graph.seed);
    const providers = new Set(filters.providers), types = new Set(filters.types), relations = new Set(filters.relations);
    let nodes = graph.nodes.filter(({ resource }) => {
        const ref = resource.ref, id = resourceURI(ref);
        if (id === seed) return true;
        const status = live.get(id)?.status;
        return !providers.has(ref.owner) && !types.has(resourceTypeKey(ref)) &&
            !(filters.hideUnavailable && (status === "missing" || status === "unavailable"));
    });
    const ids = new Set(nodes.map(({ resource }) => resourceURI(resource.ref)));
    const edges = graph.edges.filter(edge => ids.has(resourceURI(edge.source)) &&
        ids.has(resourceURI(edge.target)) && !relations.has(relationTypeKey(edge.source.owner, edge.kind)));
    if (filters.hideIsolated) {
        const incident = new Set(edges.flatMap(edge => [resourceURI(edge.source), resourceURI(edge.target)]));
        nodes = nodes.filter(({ resource }) => {
            const id = resourceURI(resource.ref);
            return id === seed || incident.has(id);
        });
    }
    return { ...graph, nodes, edges };
}
