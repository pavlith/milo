// Each activation owns its own loader. Share a successful document and in-flight
// reads, but never retain a rejected request: a later mount can retry.
export function createDocumentLoader(load: () => Promise<string>): () => Promise<string> {
    let pending: Promise<string> | undefined;
    return () => (pending ??= Promise.resolve().then(load).catch((error: unknown) => {
        pending = undefined;
        throw error;
    }));
}

/** Warm only the document cache; never instantiate a plugin surface. */
export function scheduleDocumentPreload(load: () => Promise<string>, signal: AbortSignal, delay = 250): () => void {
    if (signal.aborted) return () => {};
    const cancel = () => {
        clearTimeout(timer);
        signal.removeEventListener("abort", cancel);
    };
    const timer = setTimeout(() => {
        cancel();
        if (!signal.aborted) void Promise.resolve().then(() => {
            if (!signal.aborted) return load();
        }).catch(() => { /* Demand loading can retry. */ });
    }, delay);
    signal.addEventListener("abort", cancel, { once: true });
    return cancel;
}
