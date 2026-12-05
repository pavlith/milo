export interface PageProgress {
    loaded: boolean;
    failed: boolean;
    items: readonly unknown[];
    loading?: boolean;
    operation?: "refresh" | "more";
}

export function pagePhase(page: PageProgress, searching = false) {
    if (page.failed) {
        if (!page.loaded) return "initial-failed";
        return page.operation === "more" ? "more-failed" : "refresh-failed";
    }
    if (!page.loaded) return "initial";
    if (page.loading) return page.operation === "more" ? "more" : "refreshing";
    if (!page.items.length) return searching ? "no-results" : "empty";
    return "loaded";
}
