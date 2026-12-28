import { createContext, getContext, setContext } from 'svelte';
import type { Readable } from 'svelte/store';
import type { Translate } from '../../runtime/model/text.ts';
import type { PreferenceStorage } from '../../runtime/model/platform.ts';

/** Optional outside sidebar panes. Read inside a rune to track the active pane. */
const paneVisibility = Symbol();
export const usePaneVisibility = () => getContext<(() => boolean) | undefined>(paneVisibility);
export const providePaneVisibility = (visible: () => boolean) => setContext(paneVisibility, visible);

export interface WorkbenchPresentation {
    readonly translate: Readable<Translate>;
    readonly preferences: PreferenceStorage;
    readonly root?: () => HTMLElement | undefined;
}

export const [useWorkbenchPresentation, provideWorkbenchPresentation] =
    createContext<WorkbenchPresentation>();
