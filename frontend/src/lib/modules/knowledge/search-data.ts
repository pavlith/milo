import { resourceURI, validResourceProjection, validResourceRef, validResourceRelation, type ResourceProjection, type ResourceRef, type ResourceRelation } from "@milo-platform/plugin-ui/resource";

export const maxKnowledgeHits = 25;
export const openSearchResourceID = "milo.knowledge.open-search-resource";
export type SearchProvenance = { seed: ResourceRef; edge: ResourceRelation };
export type KnowledgeHit = { resource: ResourceProjection; match: "title" | "content" | "relation"; snippet?: string; partial?: boolean; via?: SearchProvenance };
export type KnowledgeSearchResult = { items: KnowledgeHit[]; incomplete: boolean; truncated: boolean };

function object(value: unknown): value is Record<string, unknown> {
    return !!value && typeof value === "object" && !Array.isArray(value);
}

export function parseKnowledgeSearch(value: unknown, limit: number): KnowledgeSearchResult {
    if (!Number.isInteger(limit) || limit < 1 || limit > maxKnowledgeHits || !object(value) ||
        typeof value.incomplete !== "boolean" || typeof value.truncated !== "boolean" ||
        !Array.isArray(value.items) || value.items.length > limit) throw Error("Invalid knowledge search result");
    const seen = new Set<string>();
    const direct = new Set<string>();
    let related = false;
    const items: KnowledgeHit[] = [];
    for (const hit of value.items) {
        if (!object(hit) || !validResourceProjection(hit.resource) ||
            (hit.match !== "title" && hit.match !== "content" && hit.match !== "relation") ||
            (hit.match === "content" && !hit.resource.revision) ||
            (hit.snippet !== undefined && (typeof hit.snippet !== "string" ||
                new TextEncoder().encode(hit.snippet).length > 512 ||
                /\p{Cs}/u.test(hit.snippet) || /\p{Cc}/u.test(hit.snippet.replace(/[\n\t]/g, "")))) ||
            (hit.partial !== undefined && typeof hit.partial !== "boolean")) throw Error("Invalid knowledge search hit");
        const address = resourceURI(hit.resource.ref);
        if (seen.has(address)) throw Error("Duplicate knowledge resource");
        seen.add(address);
        let via: SearchProvenance | undefined;
        if (hit.match === "relation") {
            if (hit.snippet !== undefined || hit.partial !== undefined || !object(hit.via) ||
                !validResourceRef(hit.via.seed) || !validResourceRelation(hit.via.edge)) throw Error("Invalid related hit");
            const seed = resourceURI(hit.via.seed);
            const source = resourceURI(hit.via.edge.source), target = resourceURI(hit.via.edge.target);
            if (!direct.has(seed) || !((source === seed && target === address) || (target === seed && source === address)))
                throw Error("Disconnected related hit");
            via = { seed: hit.via.seed, edge: hit.via.edge };
            related = true;
        } else {
            if (related || hit.via !== undefined) throw Error("Invalid direct hit");
            direct.add(address);
        }
        items.push({ resource: hit.resource, match: hit.match, snippet: hit.snippet, partial: hit.partial, via });
    }
    return { items, incomplete: value.incomplete, truncated: value.truncated };
}

// The complete canonical URI remains the action argument; the shorter
// Workbench ID is only a selection key, never an identity or access grant.
function resultID(address: string): string {
    let hash = 2166136261;
    for (let i = 0; i < address.length; i++) hash = Math.imul(hash ^ address.charCodeAt(i), 16777619) >>> 0;
    return "hit-" + hash.toString(16).padStart(8, "0");
}

export function relatedDescription(hit: KnowledgeHit, result: KnowledgeSearchResult, locale: "en" | "ru"): string | undefined {
    if (!hit.via) return;
    const seed = result.items.find(item => resourceURI(item.resource.ref) === resourceURI(hit.via!.seed));
    const incoming = resourceURI(hit.via.edge.target) === resourceURI(hit.via.seed);
    const label = locale === "ru" ? "Связанный ресурс" : "Related resource";
    return label + " · " + (seed?.resource.title ?? resourceURI(hit.via.seed)) + (incoming ? " ← " : " → ") + hit.via.edge.kind;
}

export function knowledgeSearchItems(result: KnowledgeSearchResult, graphActionID: string) {
    const ids = new Set<string>();
    return result.items.map(hit => {
        const { resource, snippet, partial } = hit;
        const address = resourceURI(resource.ref);
        const base = resultID(address);
        let id = base, suffix = 1;
        while (ids.has(id)) id = base + "-" + suffix++;
        ids.add(id);
        const source = resource.ref.owner + " / " + resource.ref.type;
        const description = snippet ? source + " · " + snippet : source;
        return {
            id, title: resource.title, resource: address,
            description: relatedDescription(hit, result, "en") ?? description + (partial ? " · Partial content" : ""),
            descriptionRU: relatedDescription(hit, result, "ru") ?? description + (partial ? " · Частичное содержимое" : ""),
            action: { id: openSearchResourceID, args: { resource: address } },
            detailAction: { id: graphActionID, args: { resource: address } },
        };
    });
}
