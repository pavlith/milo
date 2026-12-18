type Cleanup = () => unknown;

/** Instance-owned cancellation and deterministic, LIFO resource cleanup. */
export class Lifetime {
    private readonly controller = new AbortController();
    private cleanups = new Set<() => Promise<void>>();
    private completion?: Promise<void>;
    private readonly report: (error: unknown) => void;
    constructor(report: (error: unknown) => void = console.error) { this.report = report; }
    get signal() { return this.controller.signal; }
    get disposed() { return this.signal.aborted; }
    add(cleanup: Cleanup): () => void {
        let pending: Promise<void> | undefined;
        const release = () => {
            if (pending) return pending;
            this.cleanups.delete(release);
            let finish!: () => void;
            pending = new Promise<void>(resolve => { finish = resolve; });
            try {
                void Promise.resolve(cleanup()).catch(this.report).finally(finish);
            } catch (error) {
                this.report(error);
                finish();
            }
            return pending;
        };
        if (this.disposed) void release();
        else this.cleanups.add(release);
        return () => { void release(); };
    }
    dispose(): Promise<void> {
        if (this.completion) return this.completion;
        let finish!: () => void;
        this.completion = new Promise<void>(resolve => { finish = resolve; });
        this.controller.abort();
        const pending = [...this.cleanups].reverse().map(release => release());
        void Promise.allSettled(pending).then(() => finish());
        return this.completion;
    }
}

export const createWorkbenchLifetime = (report?: (error: unknown) => void) => new Lifetime(report);
