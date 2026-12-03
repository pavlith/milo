interface Revision {
    revision: number;
}

export type ProjectionState<T> =
    | { status: "loading" } | { status: "ready"; value: T } | { status: "error"; error: string };

export type ReconcileInterval<T> = number | ((current: T | undefined) => number);

const retryMinMS = 250;
const retryMaxMS = 5_000;

// Listen before loading. Snapshots cover buffered deltas at or below their
// revision. A gap (including buffer overflow) triggers a fresh snapshot.
// Retry without spinning if the backend cannot yet supply the missing revision.
export function connectProjection<T extends Revision, D extends Revision>(
    load: () => PromiseLike<T>,
    listen: (receive: (delta: D) => void) => () => void,
    apply: (current: T, delta: D) => T,
    update: (state: ProjectionState<T>) => void,
    applied?: (delta: D) => void,
    reconcileEveryMS: ReconcileInterval<T> = 0
) {
    let current: T | undefined;
    let publishedRevision: number | undefined;
    let loading = false;
    let stopped = false;
    let newest = 0;
    let retryDelay = retryMinMS;
    let retryTimer: ReturnType<typeof setTimeout> | undefined;
    let pollTimer: ReturnType<typeof setTimeout> | undefined;
    let pollDelay = 0;
    const pending = new Map<number, D>();

    function clearPoll() {
        clearTimeout(pollTimer);
        pollTimer = undefined;
    }

    function clearRetry() {
        clearTimeout(retryTimer);
        retryTimer = undefined;
        retryDelay = retryMinMS;
    }

    function schedulePoll() {
        if (stopped || loading || retryTimer !== undefined) return;
        const delay = typeof reconcileEveryMS === "function" ? reconcileEveryMS(current) : reconcileEveryMS;
        if (pollTimer !== undefined && pollDelay === delay) return;
        clearPoll();
        if (!Number.isFinite(delay) || delay <= 0) return;
        pollDelay = delay;
        pollTimer = setTimeout(() => {
            pollTimer = undefined;
            void refresh();
        }, delay);
    }

    function scheduleRetry() {
        if (stopped || retryTimer !== undefined) return;
        clearPoll();
        retryTimer = setTimeout(() => {
            retryTimer = undefined;
            void refresh();
        }, retryDelay);
        retryDelay = Math.min(retryDelay * 2, retryMaxMS);
    }

    function drain() {
        if (!current) return;
        for (const revision of pending.keys()) {
            if (revision <= current.revision) pending.delete(revision);
        }
        for (let delta = pending.get(current.revision + 1); delta; delta = pending.get(current.revision + 1)) {
            current = apply(current, delta);
            pending.delete(delta.revision);
            applied?.(delta);
        }
        if (publishedRevision !== current.revision) {
            publishedRevision = current.revision;
            update({ status: "ready", value: current });
        }
    }

    async function refresh() {
        if (loading || stopped) return;
        clearPoll();
        loading = true;
        try {
            const snapshot = await load();
            if (stopped) return;
            if (!current || snapshot.revision > current.revision) current = snapshot;
            drain();
        } catch (error) {
            if (!stopped) {
                // Preserve the last known state on a transient background failure.
                if (!current) update({ status: "error", error: String(error) });
                scheduleRetry();
            }
            return;
        } finally {
            loading = false;
        }
        if (stopped) return;
        if (current && current.revision < newest) scheduleRetry();
        else {
            clearRetry();
            schedulePoll();
        }
    }

    const unsubscribe = listen((delta) => {
        if (stopped || delta.revision <= (current?.revision ?? -1)) return;
        newest = Math.max(newest, delta.revision);
        if (pending.size >= 256) pending.clear();
        pending.set(delta.revision, delta);
        if (loading) return;
        drain();
        if (!current || current.revision < newest) {
            // Recover a newly observed gap immediately, but do not bypass backoff.
            if (retryTimer === undefined) void refresh();
        } else {
            clearRetry();
            schedulePoll();
        }
    });
    void refresh();

    return () => {
        stopped = true;
        clearPoll();
        clearRetry();
        pending.clear();
        unsubscribe();
    };
}
