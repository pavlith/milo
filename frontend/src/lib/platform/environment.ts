import { ThemeRegistry } from '@milo-platform/theme/registry';
import { writable } from "svelte/store";
import type { ColorScheme, PreferenceStorage, ThemeMode } from "./types.ts";

export interface PlatformEnvironment {
    storage: () => PreferenceStorage;
    systemTheme: Pick<MediaQueryList, "matches" | "addEventListener" | "removeEventListener">;
    applyTheme: (color: ColorScheme) => void;
}

export function browserEnvironment(window: Window): PlatformEnvironment {
    return {
        storage: () => window.localStorage,
        systemTheme: window.matchMedia("(prefers-color-scheme: dark)"),
        applyTheme: (color) => {
            const root = window.document.documentElement;
            root.classList.toggle("dark", color === "dark");
            root.style.colorScheme = color;
        },
    };
}

export function normalizeTheme(mode: string | undefined): ThemeMode {
    return mode === "light" || mode === "dark" ? mode : "system";
}

export function createPlatformResources({ storage, systemTheme, applyTheme }: PlatformEnvironment) {
    const controller = new AbortController();
    const { signal } = controller;
    // Access the profile lazily. A host may deny access, including on lookup
    // of localStorage itself. Callers handle failures without marking writes saved.
    const preferences: PreferenceStorage = {
        getItem: (key) => storage().getItem(key),
        setItem: (key, value) => storage().setItem(key, value),
        removeItem: (key) => storage().removeItem(key),
    };
    const themes = new ThemeRegistry<{ id: ColorScheme; label: string; scheme: ColorScheme }>();
    themes.register({ id: 'light', label: 'Light', scheme: 'light' });
    themes.register({ id: 'dark', label: 'Dark', scheme: 'dark' });
    signal.addEventListener('abort', () => themes.clear(), { once: true });
    let mode: ThemeMode = "system";
    const color = writable<ColorScheme>();

    function updateTheme() {
        if (signal.aborted) return;
        const resolved = mode === "system" ? (systemTheme.matches ? "dark" : "light") : mode;
        applyTheme(themes.get(resolved)!.scheme);
        color.set(resolved);
    }
    updateTheme();
    systemTheme.addEventListener("change", updateTheme);
    signal.addEventListener("abort", () => systemTheme.removeEventListener("change", updateTheme), { once: true });

    return {
        preferences,
        theme: {
            registry: themes,
            subscribe: color.subscribe,
            setMode(next: ThemeMode) {
                mode = next;
                updateTheme();
            },
        },
        signal,
        dispose: () => controller.abort(),
    };
}
