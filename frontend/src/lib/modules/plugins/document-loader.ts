// Each activation owns its own loader. Share a successful document and in-flight
// reads, but never retain a rejected request: a later mount can retry.
export function createDocumentLoader(load: () => Promise<string>): () => Promise<string> {
    let pending: Promise<string> | undefined;
    return () => {
        if (pending) {
            if (import.meta.env?.DEV) console.debug("Plugin document cache hit");
            return pending;
        }
        const start = performance.now();
        pending = Promise.resolve().then(load).then(html => {
            if (import.meta.env?.DEV) console.debug("Plugin document cache miss, load ms", performance.now() - start);
            return html;
        }).catch((error: unknown) => {
            pending = undefined;
            throw error;
        });
        return pending;
    };
}

const warming = new Set<() => Promise<string>>();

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
            if (signal.aborted || warming.has(load) || warming.size >= 2) return;
            warming.add(load);
            return Promise.resolve().then(load).finally(() => warming.delete(load));
        }).catch(() => { /* Demand loading can retry. */ });
    }, delay);
    signal.addEventListener("abort", cancel, { once: true });
    return cancel;
}
