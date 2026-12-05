export function searchTerms(query: string): string[] {
    return query.trim().toLowerCase().split(/\s+/).filter(Boolean);
}

/** Match all query terms against the caller's searchable text. */
export function filterByText<T>(items: readonly T[], terms: readonly string[], textOf: (item: T) => string): readonly T[] {
    if (!terms.length) return items;
    return items.filter(item => {
        const text = textOf(item).toLowerCase();
        return terms.every(term => text.includes(term));
    });
}
