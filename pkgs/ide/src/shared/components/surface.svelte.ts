import { surfaceKey } from '../../runtime/contributions.ts';
import type { SurfaceRetention } from '../../runtime/shared/surface-cache.ts';
import { providePaneVisibility, useSurfaceCache } from './context.ts';

export function useSurface(
    entry: () => SurfaceRetention & { id: string },
    visible: () => boolean
) {
    const cache = useSurfaceCache();
    providePaneVisibility(visible);
    let mounted = $state(false);
    const active = $derived(visible());
    const canEvict = $derived(entry().retention === 'recreatable' && entry().canEvict);
    const prepare = $derived(entry().prepareEviction);
    const id = $derived(surfaceKey(entry()));
    $effect(() => {
        if (active) mounted = true;
        else if (mounted && canEvict && prepare) {
            const guard = canEvict;
            return cache.retain(id, () => !visible() && guard(), prepare, () => { mounted = false; });
        }
    });
    return () => active || mounted;
}
