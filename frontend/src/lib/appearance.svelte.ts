import { appearanceDefaults, AppearanceRuntime, Preferences } from '@pavlith/ide/appearance';
import type { PreferenceStorage } from '@pavlith/ide/runtime/model/platform';

// Only these theme IDs have a representation in the Go choice schema.
export const shellThemes = { system: 'system', light: 'vs', dark: 'vs-dark' } as const;

const settingsKey = 'milo.appearance.v1';
const themesKey = 'milo.themes.v1';
export function profileAppearance(storage: PreferenceStorage) {
    const raw = storage.getItem(settingsKey);
    const saved = raw === null ? undefined : JSON.parse(raw);
    if (saved && (saved.version !== 1 || !saved.settings || typeof saved.settings !== 'object' || Array.isArray(saved.settings)))
        throw Error('Invalid appearance preferences');
    if (saved) {
        const shape = new Preferences().getSettings();
        if (Object.entries(saved.settings).some(([key, value]) => !(key in shape) || typeof value !== typeof shape[key]))
            throw Error('Invalid appearance preferences');
    }
    const themes = storage.getItem(themesKey);
    const appearance = new AppearanceRuntime({ settings: { ...appearanceDefaults, ...saved?.settings },
        themeStorage: { initial: themes === null ? undefined : JSON.parse(themes),
            save: value => storage.setItem(themesKey, JSON.stringify(value)) } });
    let encoded = raw;
    return { appearance, restored: !!saved?.settings.theme, save() {
        const next = JSON.stringify({ version: 1, settings: appearance.prefs.getSettings() });
        if (next !== encoded) { storage.setItem(settingsKey, next); encoded = next; }
    } };
}
