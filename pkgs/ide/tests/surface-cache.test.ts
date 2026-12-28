import { afterEach, expect, it, vi } from 'vitest';
import { SurfaceCache, defaultSurfaceCachePolicy } from '../src/runtime/shared/surface-cache';

afterEach(() => {
    vi.useRealTimers();
});

it('cancels pending disposal on reactivation and releases idle timers', async () => {
    vi.useFakeTimers();
    const cache = new SurfaceCache();
    const dispose = vi.fn();
    const prepare = vi.fn((_signal: AbortSignal) => new Promise<boolean>(() => {}));
    const activate = cache.retain('panel', () => true, prepare, dispose);
    await vi.advanceTimersByTimeAsync(defaultSurfaceCachePolicy.idleTimeoutMs);
    const signal = prepare.mock.calls[0][0];
    activate();
    await vi.advanceTimersByTimeAsync(0);
    expect(signal.aborted).toBe(true);
    expect(dispose).not.toHaveBeenCalled();
    expect(vi.getTimerCount()).toBe(0);
});

it('keeps vetoed, failed and timed out views while freeing a ready inactive panel', async () => {
    vi.useFakeTimers();
    const cache = new SurfaceCache();
    const dispose = vi.fn();
    let safe = true;
    const releases = [
        cache.retain('dirty', () => safe, async () => { safe = false; return true; }, dispose),
        cache.retain('failed', () => true, async () => { throw Error('failed'); }, dispose),
        cache.retain('stuck', () => true, () => new Promise(() => {}), dispose),
    ];
    const ready = vi.fn();
    cache.retain('ready', () => true, async () => true, ready);
    await vi.advanceTimersByTimeAsync(defaultSurfaceCachePolicy.idleTimeoutMs + 2001);
    expect(ready).toHaveBeenCalledOnce();
    expect(dispose).not.toHaveBeenCalled();
    for (const release of releases) release();
    expect(vi.getTimerCount()).toBe(0);
});
