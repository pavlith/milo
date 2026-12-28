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
