import { resourceURI, validResourceProjection, type ResourceProjection } from "@milo-platform/plugin-ui/resource";

export const maxKnowledgeHits = 25;
export const openSearchResourceID = "milo.knowledge.open-search-resource";
export type KnowledgeHit = { resource: ResourceProjection; match: "title" | "content"; snippet?: string; partial?: boolean };
export type KnowledgeSearchResult = { items: KnowledgeHit[]; incomplete: boolean; truncated: boolean };

function object(value: unknown): value is Record<string, unknown> {
    return !!value && typeof value === "object" && !Array.isArray(value);
}

export function parseKnowledgeSearch(value: unknown, limit: number): KnowledgeSearchResult {
    if (!Number.isInteger(limit) || limit < 1 || limit > maxKnowledgeHits || !object(value) ||
        typeof value.incomplete !== "boolean" || typeof value.truncated !== "boolean" ||
        !Array.isArray(value.items) || value.items.length > limit) throw Error("Invalid knowledge search result");
    const seen = new Set<string>();
    const items: KnowledgeHit[] = [];
    for (const hit of value.items) {
        if (!object(hit) || !validResourceProjection(hit.resource) ||
            (hit.match !== "title" && hit.match !== "content") ||
            (hit.match === "content" && !hit.resource.revision) ||
            (hit.snippet !== undefined && (typeof hit.snippet !== "string" ||
                new TextEncoder().encode(hit.snippet).length > 512 ||
                /\p{Cs}/u.test(hit.snippet) || /\p{Cc}/u.test(hit.snippet.replace(/[\n\t]/g, "")))) ||
            (hit.partial !== undefined && typeof hit.partial !== "boolean")) throw Error("Invalid knowledge search hit");
        const address = resourceURI(hit.resource.ref);
        if (seen.has(address)) throw Error("Duplicate knowledge resource");
        seen.add(address);
        items.push({ resource: hit.resource, match: hit.match, snippet: hit.snippet, partial: hit.partial });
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

export function knowledgeSearchItems(result: KnowledgeSearchResult, graphActionID: string) {
    const ids = new Set<string>();
    return result.items.map(({ resource, snippet, partial }) => {
        const address = resourceURI(resource.ref);
        const base = resultID(address);
        let id = base, suffix = 1;
        while (ids.has(id)) id = base + "-" + suffix++;
        ids.add(id);
        const source = resource.ref.owner + " / " + resource.ref.type;
        const description = snippet ? source + " · " + snippet : source;
        return {
            id, title: resource.title, resource: address,
            description: description + (partial ? " · Partial content" : ""),
            descriptionRU: description + (partial ? " · Частичное содержимое" : ""),
            action: { id: openSearchResourceID, args: { resource: address } },
            detailAction: { id: graphActionID, args: { resource: address } },
        };
    });
}
