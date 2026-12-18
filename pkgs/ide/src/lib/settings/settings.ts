import { normalizeDensity } from '@milo-platform/theme/appearance';
import type { WorkbenchState } from '../workbench/state.svelte';
import type { Settings } from './preferences.svelte';

import { flatObject, normalizeFlatObject } from '../common/objects';
export { flatObject, normalizeFlatObject };
export function createSettings(bench: WorkbenchState) {
    const update = (value: Partial<Settings>) => bench.prefs.update(value);
    return {
        flatObject,
        normalizeFlatObject,
        flatObject2JSONString: (value: object) => JSON.stringify(flatObject(value), null, 4),
        toJSONString: (value: object, space = 4) => JSON.stringify(value, null, space),
        getSettings: () => bench.prefs.getSettings(),
        append: (settings: Record<string, unknown>) => bench.prefs.append(settings),
        update,
        applySettings: update,
        onChangeSettings: (fn: (settings: Settings) => void) => bench.events.on('settings', fn),
        openSettings: () => (bench.auxiliary = 'Settings'),
        openSettingsInEditor: () => bench.openSettings(),
        getDefaultSettingsTab: () => bench.settingsFile,
    };
}

export function parseSettings(text: string, bench: WorkbenchState) {
    const result = normalizeFlatObject<Partial<Settings>>(text);
    const current = bench.prefs.getSettings();
    for (const key of Object.keys(result) as (keyof Settings)[]) {
        if (!Object.hasOwn(current, key) || typeof current[key] !== typeof result[key])
            throw Error('Invalid setting: ' + key);
    }
    if (result.iconTheme !== undefined && !bench.icons.registry.has(result.iconTheme))
        throw Error('Unknown icon theme');
    if (result.theme !== undefined && !bench.themes.getThemeById(result.theme))
        throw Error('Unknown theme');
    if (result.editorTheme && !bench.themes.getThemeById(result.editorTheme))
        throw Error('Unknown editor theme');
    if (result.density !== undefined && !normalizeDensity(result.density))
        throw Error('Unknown density');
    if (result.locale !== undefined && !bench.prefs.packs.has(result.locale))
        throw Error('Unknown language');
    if (
        result.fontSize !== undefined &&
        (!Number.isInteger(result.fontSize) || result.fontSize < 10 || result.fontSize > 32)
    )
        throw Error('Font size must be an integer from 10 to 32');
    return result;
}
