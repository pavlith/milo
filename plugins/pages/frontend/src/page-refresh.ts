type Ref = { id: string; revision: number };

/** Read an external update only while the caller still owns the same clean snapshot. */
export async function changedPage<T extends Ref>(
    current: () => Ref | undefined,
    header: (id: string, signal: AbortSignal) => Promise<Ref | null>,
    read: (id: string, signal: AbortSignal) => Promise<T | null>,
    signal: AbortSignal,
): Promise<T | undefined> {
    const expected = current();
    if (!expected || expected.revision < 1 || signal.aborted) return;
    const unchanged = () => {
        const now = current();
        return !signal.aborted && now?.id === expected.id && now.revision === expected.revision;
    };
    const latest = await header(expected.id, signal);
    if (!unchanged() || !latest || latest.id !== expected.id || latest.revision <= expected.revision) return;
    const page = await read(expected.id, signal);
    if (unchanged() && page?.id === expected.id && page.revision >= latest.revision) return page;
}
