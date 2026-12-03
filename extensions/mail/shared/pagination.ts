export type Page<T, C> = { items: readonly T[]; next: C };

export function latestRequest() {
    let revision = 0;
    return {
        begin() {
            const request = ++revision;
            return () => request === revision;
        },
        invalidate() {
            revision++;
        },
    };
}

export function mergePage<T>(items: readonly T[], next: readonly T[], key: (item: T) => string | number) {
    const merged = new Map(items.map((item) => [key(item), item]));
    for (const item of next) merged.set(key(item), item);
    return [...merged.values()];
}

export async function readPages<T, C>(
    load: (cursor: C) => Promise<Page<T, C>>,
    cursor: C,
    count: number,
    key: (item: T) => string | number,
    current: () => boolean
) {
    let items: T[] = [];
    let pages = 0;
    do {
        const page = await load(cursor);
        if (!current()) return;
        items = mergePage(items, page.items, key);
        cursor = page.next;
    } while (cursor && ++pages < count);
    return { items, next: cursor };
}
