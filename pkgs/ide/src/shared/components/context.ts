import { createContext } from 'svelte';
import type { Readable } from 'svelte/store';
import type { Translate } from '../../runtime/model/text.ts';
import type { PreferenceStorage } from '../../runtime/model/platform.ts';

export interface WorkbenchPresentation {
    readonly translate: Readable<Translate>;
    readonly preferences: PreferenceStorage;
    readonly root?: () => HTMLElement | undefined;
}

export const [useWorkbenchPresentation, provideWorkbenchPresentation] =
    createContext<WorkbenchPresentation>();
