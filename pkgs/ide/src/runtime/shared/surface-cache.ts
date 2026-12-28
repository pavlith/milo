export interface CachedSurface {
    id: string;
    lastUsedAt: number;
    active: boolean;
    recreatable: boolean;
    protected?: boolean;
}

export interface SurfaceCachePolicy {
    maxInactiveSurfaces: number;
    idleTimeoutMs: number;
}

export const defaultSurfaceCachePolicy: Readonly<SurfaceCachePolicy> = {
    maxInactiveSurfaces: 6,
    idleTimeoutMs: 600_000,
};

/** Pure eviction planner. The caller owns mounting, timestamps and protection. */
export function planSurfaceEvictions(
    surfaces: readonly CachedSurface[],
    now: number,
    policy: Readonly<SurfaceCachePolicy> = defaultSurfaceCachePolicy,
): string[] {
    if (!Number.isFinite(now) || !Number.isSafeInteger(policy.maxInactiveSurfaces) ||
        policy.maxInactiveSurfaces < 0 || !Number.isFinite(policy.idleTimeoutMs) ||
        policy.idleTimeoutMs < 0) return [];
    const inactive = surfaces.filter(surface => !surface.active);
    const candidates = inactive.filter(surface =>
        surface.recreatable && !surface.protected && Number.isFinite(surface.lastUsedAt)
    ).sort((a, b) => a.lastUsedAt - b.lastUsedAt || (a.id < b.id ? -1 : a.id > b.id ? 1 : 0));
    const evicted: string[] = [];
    // Persistent views do not compete for the recreatable cache budget.
    let remaining = inactive.filter(surface => surface.recreatable).length;
    for (const surface of candidates) {
        if (now - surface.lastUsedAt >= policy.idleTimeoutMs ||
            remaining > policy.maxInactiveSurfaces) {
            evicted.push(surface.id);
            remaining--;
        }
    }
    return evicted;
}

export interface SurfaceRetention {
    /** Persistent unless restoration and both eviction guards are supplied. */
    retention?: 'persistent' | 'recreatable';
    canEvict?: () => boolean;
    prepareEviction?: (signal: AbortSignal) => Promise<boolean>;
}

interface InactiveSurface extends CachedSurface {
    canEvict: () => boolean;
    prepare: (signal: AbortSignal) => Promise<boolean>;
    dispose: () => void;
    attempt?: AbortController;
}

/** One budget per Workbench. Only mounted, hidden, restorable panes enter the queue. */
export class SurfaceCache {
    readonly #inactive = new Map<string, InactiveSurface>();
    #timer?: ReturnType<typeof setTimeout>;
    #running = false;

    retain(id: string, canEvict: InactiveSurface['canEvict'], prepare: InactiveSurface['prepare'], dispose: () => void) {
        const entry: InactiveSurface = {
            id, canEvict, prepare, dispose, lastUsedAt: Date.now(), active: false, recreatable: true,
        };
        this.#inactive.set(id, entry);
        this.#schedule();
        return () => {
            if (this.#inactive.get(id) !== entry) return;
            this.#inactive.delete(id);
            entry.attempt?.abort();
            this.#schedule();
        };
    }

    #schedule(retry = false) {
        clearTimeout(this.#timer);
        if (this.#running || !this.#inactive.size) return;
        const oldest = this.#inactive.values().next().value!;
        const { idleTimeoutMs, maxInactiveSurfaces } = defaultSurfaceCachePolicy;
        const delay = this.#inactive.size > maxInactiveSurfaces ? 0 : oldest.lastUsedAt + idleTimeoutMs - Date.now();
        this.#timer = setTimeout(() => void this.#prune(), Math.max(retry ? 30_000 : 0, delay));
    }

    async #prune() {
        this.#running = true;
        const allowed = (entry: InactiveSurface) => {
            try {
                return this.#inactive.get(entry.id) === entry && entry.canEvict() === true;
            } catch {
                return false;
            }
        };
        try {
            const entries = [...this.#inactive.values()];
            for (const entry of entries) entry.protected = !allowed(entry);
            const candidates = new Set(planSurfaceEvictions(entries, Date.now()));
            for (const entry of entries) {
                if (!candidates.has(entry.id) || !allowed(entry)) continue;
                const attempt = new AbortController();
                entry.attempt = attempt;
                const { signal } = attempt;
                const deadline = performance.now() + 2000;
                const timeout = setTimeout(() => attempt.abort(), 2000);
                try {
                    const aborted = new Promise<boolean>(resolve =>
                        signal.addEventListener('abort', () => resolve(false), { once: true }));
                    const ready = await Promise.race([entry.prepare(signal), aborted]);
                    if (ready === true && !signal.aborted && performance.now() < deadline && allowed(entry)) {
                        this.#inactive.delete(entry.id);
                        entry.dispose();
                    } else attempt.abort();
                } catch {
                    attempt.abort();
                } finally {
                    clearTimeout(timeout);
                    entry.attempt = undefined;
                }
            }
        } finally {
            this.#running = false;
            this.#schedule(true);
        }
    }
}
