import { dialogFocus } from "$lib/components/ui/dialog/dialog-focus";
import type { PreferenceStorage } from "$lib/platform/types";
import { writable } from "svelte/store";
import { loadSettingsCategory, saveSettingsCategory } from "./entries";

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
