import { dialogFocus } from "$lib/components/ui/dialog/dialog-focus";
import type { PreferenceStorage } from "$lib/platform/types";
import { nativeSettings } from "$lib/platform/desktop/services";
import { SvelteSet } from "svelte/reactivity";
import { writable } from "svelte/store";
import type { Change, Setting, Snapshot } from "../../../../bindings/github.com/pavlith/milo/modules/settings/models";
import { backendStore } from "../backend-store";
import { runGuarded } from "../operation-guard";
import type { ProjectionState } from "../projection";
import { applySettings, loadSettingsCategory, saveSettingsCategory } from "./entries";

export const themeID = "settings.appearance.theme";
export const toastsID = "settings.general.notification-toasts";
export const editorStatusID = "settings.workbench.editor-status";

export const settingsOpen = writable(false);
export const settingsFocus = dialogFocus("[data-command-center]");
export function createSettingsNavigation(storage: PreferenceStorage) {
    const selectedCategory = writable(loadSettingsCategory(storage));
    return {
        selectedCategory,
        selectCategory(category: string) {
            selectedCategory.set(category);
            saveSettingsCategory(category, storage);
        },
    };
}

export type SettingsNavigation = ReturnType<typeof createSettingsNavigation>;

export const settingsAPI = nativeSettings.connect;

export const settings = backendStore<Snapshot, Change>(async () => {
    const api = await settingsAPI();
    return { load: api.List, listen: nativeSettings.onChanged };
}, applySettings);

type Mutation = (api: Awaited<ReturnType<typeof settingsAPI>>) => PromiseLike<void>;
const pending = new SvelteSet<string>();
const categoryKey = (category: string) => "category:" + category;

export function settingPending({ id, category }: Setting["schema"]) {
    return pending.has(id) || pending.has(categoryKey(category));
}

export function updateSetting(schema: Setting["schema"], mutate: Mutation) {
    if (settingPending(schema)) return;
    return runGuarded(pending, [schema.id], async () => mutate(await settingsAPI()));
}

export function resetSettingsCategory(category: string, entries: readonly Setting[]) {
    const keys = [categoryKey(category), ...entries.map(({ schema }) => schema.id)];
    return runGuarded(pending, keys, async () => (await settingsAPI()).ResetCategory(category));
}

export function preference(state: SettingsState, id: string): Setting | undefined {
    return state.status === "ready" ? state.value.entries?.find(({ schema }) => schema.id === id) : undefined;
}

export type SettingsState = ProjectionState<Snapshot>;
