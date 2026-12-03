import { writable } from "svelte/store";
import { normalizeTheme } from "../../platform/environment.ts";
import type { AndroidPlatform, ThemeMode } from "../../platform/types.ts";

export const mobileThemeKey = "milo.mobile.theme";

export function createMobilePreferences({ preferences, theme }: Pick<AndroidPlatform, "preferences" | "theme">) {
    let mode: ThemeMode = "system";
    let available = true;
    try {
        mode = normalizeTheme(preferences.getItem(mobileThemeKey) ?? undefined);
    } catch {
        available = false;
    }
    theme.setMode(mode);
    const { subscribe, set } = writable({ mode, available });
    return {
        subscribe,
        setTheme(mode: ThemeMode) {
            theme.setMode(mode);
            try {
                preferences.setItem(mobileThemeKey, mode);
                set({ mode, available: true });
            } catch {
                set({ mode, available: false });
            }
        },
    };
}
