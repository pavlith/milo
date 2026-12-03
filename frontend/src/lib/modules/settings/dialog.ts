import { dialogFocus } from "$lib/components/ui/dialog/dialog-focus";
import type { PreferenceStorage } from "$lib/platform/types";
import type { Component } from "svelte";
import { get, writable } from "svelte/store";
import { loadSettingsCategory, saveSettingsCategory } from "./entries";

export const settingsOpen = writable(false);
export const settingsFocus = dialogFocus("[data-command-center]");
export function createSettingsNavigation(storage: PreferenceStorage) {
    const selectedCategory = writable(loadSettingsCategory(storage));
    const management = writable<Component | undefined>();
    function selectCategory(category: string) {
        selectedCategory.set(category);
        saveSettingsCategory(category, storage);
    }
    function openCategory(category?: string) {
        if (category) selectCategory(category);
        if (!get(settingsOpen)) settingsFocus.capture();
        settingsOpen.set(true);
    }
    return { selectedCategory, management, selectCategory, openCategory };
}

export type SettingsNavigation = ReturnType<typeof createSettingsNavigation>;
