import { mergePage, readPages, type Page } from "./pagination.ts";

export function paged<T, C>(load: (cursor: C, signal: AbortSignal) => Promise<Page<T, C>>, start: C, key: (item: T) => string | number) {
    let active: AbortController | undefined;
    let items = $state.raw<readonly T[]>([]);
    let next = $state(start);
    let loading = $state(false);
    let loaded = $state(false);
    let failed = $state(false);
    let count = 1;
    let requestedPages = 1;
    let operation = $state<"refresh" | "more">();

    async function read(append: boolean, requested = count) {
        if (append && (loading || !next)) return;
        active?.abort();
        const request = new AbortController();
        active = request;
        loading = true;
        operation = append ? "more" : "refresh";
        if (!append) requestedPages = requested;
        failed = false;
        try {
            const result = await readPages(
                (cursor) => load(cursor, request.signal), append ? next : start, append ? 1 : requested, key,
                () => !request.signal.aborted
            );
            if (!result || request.signal.aborted) return;
            items = append ? mergePage(items, result.items, key) : result.items;
            next = result.next;
            count = append ? count + 1 : requested;
            loaded = true;
        } catch {
            if (!request.signal.aborted) failed = true;
        } finally {
            if (active === request) {
                active = undefined;
                loading = false;
            }
        }
    }

    return {
        get items() {
            return items;
        },
        get next() {
            return next;
        },
        get loading() {
            return loading;
        },
        get loaded() {
            return loaded;
        },
        get failed() {
            return failed;
        },
        get operation() {
            return operation;
        },
        get count() {
            return count;
        },
        more: () => read(true),
        refresh: (pages?: number) => read(false, pages),
        retry: () => read(operation === "more", requestedPages),
        invalidate(reset = false) {
            active?.abort();
            active = undefined;
            loading = false;
            if (reset) {
                items = [];
                next = start;
                loaded = false;
                failed = false;
                count = 1;
                requestedPages = 1;
                operation = undefined;
            }
        },
    };
}
