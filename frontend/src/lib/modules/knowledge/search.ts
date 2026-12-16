import { KnowledgeSearch, KnowledgeSearchTitles, KnowledgeGraphSearch } from "../../../../bindings/github.com/pavlith/milo/desktop/host";
import { maxKnowledgeHits, parseKnowledgeSearch } from "./search-data";

export async function searchKnowledge(query: string, limit: number, signal: AbortSignal, includeRelated = false) {
    signal.throwIfAborted();
    query = query.trim();
    if (!query) return { items: [], incomplete: false, truncated: false };
    if (!Number.isInteger(limit) || limit < 1 || limit > maxKnowledgeHits) throw Error("Invalid knowledge search limit");
    const raw = await (includeRelated ? KnowledgeGraphSearch(query, limit) : KnowledgeSearch(query, limit)).cancelOn(signal);
    signal.throwIfAborted();
    return parseKnowledgeSearch(JSON.parse(raw), limit);
}

export async function searchKnowledgeTitles(query: string, limit: number, signal: AbortSignal) {
    signal.throwIfAborted();
    const raw = await KnowledgeSearchTitles(query, limit).cancelOn(signal);
    signal.throwIfAborted();
    const result = parseKnowledgeSearch(JSON.parse(raw), limit);
    if (result.items.some(item => item.match !== "title" || item.snippet !== undefined || item.partial !== undefined))
        throw Error("Invalid metadata search result");
    return result;
}
