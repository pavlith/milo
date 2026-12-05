// Each activation owns its own loader. Share a successful document and in-flight
// reads, but never retain a rejected request: a later mount can retry.
export function createDocumentLoader(load: () => Promise<string>): () => Promise<string> {
    let pending: Promise<string> | undefined;
    return () => (pending ??= Promise.resolve().then(load).catch((error: unknown) => {
        pending = undefined;
        throw error;
    }));
}
