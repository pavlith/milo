import { writable, type Readable } from "svelte/store";
import type { Setting } from "../../../../bindings/github.com/pavlith/milo/services/settings/models";
import { themeID } from "../../modules/settings/ids.ts";
import type { SettingsState } from "../../modules/settings/state.ts";
import { normalizeTheme } from "../../platform/environment.ts";
import type { AndroidPlatform, ThemeMode } from "../../platform/types.ts";

export const mobileThemeKey = "milo.mobile.theme";
export const themeModes = ["system", "light", "dark"] as const;

export function isThemeMode(value: string | null | undefined): value is ThemeMode {
    return value === "system" || value === "light" || value === "dark";
}

export function createMobilePreferences(
    { preferences, theme }: Pick<AndroidPlatform, "preferences" | "theme">,
    settings: Readable<SettingsState>,
    importTheme: (mode: ThemeMode, signal: AbortSignal) => PromiseLike<Setting>,
    signal: AbortSignal
) {
    let legacy: ThemeMode | undefined;
    try {
        const stored = preferences.getItem(mobileThemeKey);
        if (isThemeMode(stored)) legacy = stored;
    } catch {
        // The Go preference and system color scheme remain available.
    }
    let entry: Setting | undefined;
    let attempted = false;
    let migrating = !!legacy;
    let migrationFailed = false;
    let temporary: ThemeMode | undefined;
    const { subscribe, set } = writable({ mode: legacy ?? "system", migrating, migrationFailed, temporary: false });

    function publish() {
        const mode = temporary ?? (entry?.overridden || !legacy ? normalizeTheme(entry?.value.text) : legacy);
        theme.setMode(mode);
        set({ mode, migrating, migrationFailed, temporary: temporary !== undefined });
    }

    let migration: Promise<boolean> | undefined;
    function finishMigration() {
        if (!legacy) return Promise.resolve(true);
        if (migration) return migration;
        if (signal.aborted) return Promise.resolve(false);

        const mode = legacy;
        const before = entry;
        migrating = true;
        publish();
        migration = Promise.resolve().then(async () => {
            try {
                const saved = await importTheme(mode, signal);
                if (signal.aborted) return false;
                if (entry === before) entry = saved;
                legacy = undefined;
                migrationFailed = false;
                try {
                    preferences.removeItem(mobileThemeKey);
                } catch {
                    // The durable migration marker prevents a repeated import.
                }
                return true;
            } catch {
                if (!signal.aborted) migrationFailed = true;
                return false;
            } finally {
                migration = undefined;
                if (!signal.aborted) {
                    migrating = false;
                    publish();
                }
            }
        });
        return migration;
    }

    publish();
    const stop = settings.subscribe((state) => {
        if (signal.aborted) return;
        if (state.status === "ready") {
            entry = state.value.entries?.find(({ schema }) => schema.id === themeID);
            if (entry && legacy && !attempted) {
                attempted = true;
                void finishMigration();
            }
        } else if (state.status === "error" && !attempted) {
            migrating = false;
        }
        publish();
    });
    if (signal.aborted) stop();
    else signal.addEventListener("abort", stop, { once: true });
    return {
        subscribe,
        finishMigration,
        setSessionTheme(mode: ThemeMode | undefined) {
            if (signal.aborted) return;
            temporary = mode;
            publish();
        },
    };
}
