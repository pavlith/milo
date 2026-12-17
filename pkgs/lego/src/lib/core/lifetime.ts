/** Instance-owned cancellation and deterministic, LIFO resource cleanup. */
export class Lifetime {
    private readonly controller = new AbortController();
    private cleanups = new Set<() => void>();

    constructor(private readonly report: (error: unknown) => void = () => {}) {}

    get signal() {
        return this.controller.signal;
    }

    get disposed() {
        return this.signal.aborted;
    }

    /** Registers cleanup and returns an idempotent early-disposal function. */
    add(cleanup: () => void): () => void {
        let active = true;
        const release = () => {
            if (!active) return;
            active = false;
            this.cleanups.delete(release);
            try {
                cleanup();
            } catch (error) {
                this.report(error);
            }
        };
        if (this.disposed) release();
        else this.cleanups.add(release);
        return release;
    }

    dispose() {
        if (this.disposed) return;
        this.controller.abort();
        for (const release of [...this.cleanups].reverse()) release();
    }
}
