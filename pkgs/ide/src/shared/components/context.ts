import { createContext, getContext, setContext } from 'svelte';
import type { Readable } from 'svelte/store';
import type { Translate } from '../../runtime/model/text.ts';
import type { PreferenceStorage } from '../../runtime/model/platform.ts';
import { SurfaceCache } from '../../runtime/shared/surface-cache.ts';

const [useSurfaceCache, provideCache] = createContext<SurfaceCache>();

/** Optional outside Workbench panes. Read inside a rune to track the active pane. */
const paneVisibility = Symbol();
export const usePaneVisibility = () => getContext<(() => boolean) | undefined>(paneVisibility);
export const providePaneVisibility = (visible: () => boolean) => setContext(paneVisibility, visible);

export interface WorkbenchPresentation {
    readonly translate: Readable<Translate>;
    readonly preferences: PreferenceStorage;
    readonly root?: () => HTMLElement | undefined;
}

const [useWorkbenchPresentation, providePresentation] = createContext<WorkbenchPresentation>();
export { useSurfaceCache, useWorkbenchPresentation };
export function provideWorkbenchPresentation(presentation: WorkbenchPresentation) {
    provideCache(new SurfaceCache());
    return providePresentation(presentation);
}
