import { KnowledgeSearch } from "../../../../bindings/github.com/pavlith/milo/desktop/host";
import { maxKnowledgeHits, parseKnowledgeSearch } from "./search-data";

export async function searchKnowledge(query: string, limit: number, signal: AbortSignal) {
    signal.throwIfAborted();
    query = query.trim();
    if (!query) return { items: [], incomplete: false, truncated: false };
    if (!Number.isInteger(limit) || limit < 1 || limit > maxKnowledgeHits) throw Error("Invalid knowledge search limit");
    const raw = await KnowledgeSearch(query, limit).cancelOn(signal);
    signal.throwIfAborted();
    return parseKnowledgeSearch(JSON.parse(raw), limit);
}
