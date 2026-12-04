import { createContext } from "svelte";
import type { Readable } from "svelte/store";
import type { Translate } from "../model/text.ts";
import type { PreferenceStorage } from "../model/platform.ts";

export interface WorkbenchPresentation {
    readonly translate: Readable<Translate>;
    readonly preferences: PreferenceStorage;
}

export const [useWorkbenchPresentation, provideWorkbenchPresentation] = createContext<WorkbenchPresentation>();
