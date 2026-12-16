import type { RelationRequest, RelationResult } from "./relation-types.ts";

export const maxRelationListPages = 16;
export const maxRelationListRows = 128;

export type RelationListState = RelationResult & { pages: number };

// Empty candidate pages can have a continuation. Merge by the full directed
// edge key, not by the neighbor address (multiple predicates may coexist).
export function mergeRelationPage(previous: RelationListState | undefined, request: RelationRequest, page: RelationResult): RelationListState {
    if (page.indexed !== (request.direction === "incoming") || !Number.isSafeInteger(page.next) ||
        page.next < 0 || (page.next !== 0 && page.next <= request.after) ||
        !Array.isArray(page.items) || page.items.length > 8 ||
        (!page.supported && (page.items.length || page.next || page.incomplete)) ||
        (request.after === 0 && previous !== undefined) ||
        (request.after !== 0 && (!previous || previous.next !== request.after || previous.pages >= maxRelationListPages ||
            previous.indexed !== page.indexed || previous.supported !== page.supported ||
            previous.snapshot !== page.snapshot || (request.snapshot ?? "") !== previous.snapshot))) {
        throw Error("Invalid relation continuation");
    }
    const items = new Map((previous?.items ?? []).map(item => [item.key, item]));
    const keys = new Set<string>();
    for (const item of page.items) {
        if (!item.key || !item.address || keys.has(item.key)) throw Error("Invalid relation item");
        keys.add(item.key);
        items.set(item.key, item);
    }
    if (items.size > maxRelationListRows) throw Error("Relation row limit exceeded");
    return { ...page, items: [...items.values()], incomplete: page.incomplete || !!previous?.incomplete, pages: (previous?.pages ?? 0) + 1 };
}

export function canLoadMore(page: RelationListState | undefined): boolean {
    return !!page && page.next !== 0 && page.pages < maxRelationListPages && page.items.length < maxRelationListRows;
}
