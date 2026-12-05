type Cleanup = () => void | PromiseLike<void>;

// Terminal shell lifetime, not a suspend/resume or editor close protocol.
// Abort first, then synchronously start every cleanup in reverse order.
export function createWorkbenchLifetime(report: (error: unknown) => void = console.error) {
    const controller = new AbortController();
    const cleanups: Cleanup[] = [];
    let completion: Promise<void> | undefined;
    function run(cleanup: Cleanup): Promise<void> {
        try {
            return Promise.resolve(cleanup()).catch(report);
        } catch (error) {
            report(error);
            return Promise.resolve();
        }
    }
    function add(cleanup: Cleanup) {
        if (controller.signal.aborted) {
            void run(cleanup);
            return;
        }
        cleanups.push(cleanup);
    }
    function dispose(): Promise<void> {
        if (completion) return completion;
        // Set the completion before aborting: callbacks can reenter dispose.
        let finish!: () => void;
        completion = new Promise<void>((resolve) => { finish = resolve; });
        controller.abort();
        const pending = cleanups.splice(0).reverse().map(run);
        void Promise.allSettled(pending).then(() => finish());
        return completion;
    }
    return { signal: controller.signal, add, dispose };
}
