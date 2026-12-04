import { dialogFocus } from "@milo-platform/ui/shadcn/dialog/dialog-focus.ts";
import type { PreferenceStorage } from "$lib/platform/types";
import type { Component } from "svelte";
import { get, writable } from "svelte/store";
import { loadSettingsCategory, saveSettingsCategory } from "./entries";

export const settingsOpen = writable(false);
export const settingsFocus = dialogFocus("[data-command-center]");
export function createSettingsNavigation(storage: PreferenceStorage) {
    const selectedCategory = writable(loadSettingsCategory(storage));
    const selectedSection = writable<string | undefined>();
    const management = writable<Component | undefined>();
    function selectCategory(category: string, section?: string) {
        selectedSection.set(section);
        selectedCategory.set(category);
        saveSettingsCategory(category, storage);
    }
    function openCategory(category?: string, section?: string) {
        if (category) selectCategory(category, section);
        if (!get(settingsOpen)) settingsFocus.capture();
        settingsOpen.set(true);
    }
    return { selectedCategory, selectedSection, management, selectCategory, openCategory };
}

export type SettingsNavigation = ReturnType<typeof createSettingsNavigation>;
