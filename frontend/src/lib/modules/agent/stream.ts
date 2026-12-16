// The native transport publishes cumulative snapshots. Never append a snapshot
// as a delta, and ignore stale polls after completion or cancellation.
export async function followStream<T>(
    completion: PromiseLike<T>,
    poll: () => PromiseLike<string>,
    signal: AbortSignal,
    onText: (text: string) => void,
    interval = 100
): Promise<T> {
    let finished = false;
    let polling = false;
    let latest = "";
    const timer = setInterval(() => {
        if (finished || polling || signal.aborted) return;
        polling = true;
        void Promise.resolve().then(poll).then((text) => {
            if (finished || signal.aborted || typeof text !== "string" ||
                text.length > 16000 || text === latest || !text.startsWith(latest)) return;
            latest = text;
            onText(text);
        }).catch(() => {
            // A missed snapshot is harmless; the final completion is authoritative.
        }).finally(() => { polling = false; });
    }, interval);
    try {
        return await completion;
    } finally {
        finished = true;
        clearInterval(timer);
    }
}
