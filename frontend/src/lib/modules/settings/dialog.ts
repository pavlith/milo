import { dialogFocus } from "@milo-platform/ui/dialog-focus";
import type { PreferenceStorage } from "$lib/platform/types";
import type { Component } from "svelte";
import { get, writable } from "svelte/store";
import { loadSettingsCategory, saveSettingsCategory } from "./entries.ts";

export const settingsOpen = writable(false);
export const settingsFocus = dialogFocus("[data-command-center]");
export function createSettingsNavigation(storage: PreferenceStorage) {
    const storedCategory = loadSettingsCategory(storage);
    let lastSettingsCategory = storedCategory === "plugins" ? "general" : storedCategory;
    const selectedCategory = writable(lastSettingsCategory);
    const selectedSection = writable<string | undefined>();
    const management = writable<Component | undefined>();
    function selectCategory(category: string, section?: string) {
        selectedSection.set(section);
        selectedCategory.set(category);
        if (category !== "plugins") {
            lastSettingsCategory = category;
            saveSettingsCategory(category, storage);
        }
    }
    function openCategory(category?: string, section?: string) {
        if (category) selectCategory(category, section);
        else if (get(selectedCategory) === "plugins") selectCategory(lastSettingsCategory);
        if (!get(settingsOpen)) settingsFocus.capture();
        settingsOpen.set(true);
    }
    return { selectedCategory, selectedSection, management, selectCategory, openCategory };
}

export type SettingsNavigation = ReturnType<typeof createSettingsNavigation>;
