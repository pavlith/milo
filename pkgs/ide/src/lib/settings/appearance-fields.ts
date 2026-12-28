import type { AppearanceRuntime } from './appearance.svelte';
import type { Settings } from './preferences.svelte';

export const appearanceDefaults = {
    theme: 'system', editorTheme: '', density: 'compact', fontFamily: 'system-ui, sans-serif',
    uiFontSize: 13, iconSize: 16, radius: 4, spacing: 4, reducedMotion: false,
} satisfies Partial<Settings>;

export const appearanceRanges = [
    ['uiFontSize', 10, 24], ['iconSize', 12, 28], ['radius', 0, 16], ['spacing', 0, 12],
] as const;

export function appearanceChanged(prefs: Settings) {
    return Object.entries(appearanceDefaults).some(([key, value]) => prefs[key] !== value);
}

export function appearanceFields({ prefs, themes, userThemes }: AppearanceRuntime) {
    const t = (key: string) => prefs.t(key);
    const labels: Record<string, string> = {
        system: 'theme.system', vs: 'theme.light', 'vs-dark': 'theme.dark', 'hc-black': 'theme.contrast',
    };
    const catalog = themes.getThemes().map(({ id, label }) => ({
        value: id, label: Object.hasOwn(labels, id) ? t(labels[id]) : label,
    }));
    const themeGroup = { groupID: 'settings.themes', group: t('settings.themes') };
    const interfaceGroup = { groupID: 'settings.interface', group: t('settings.interface') };
    return [
        { id: 'theme', ...themeGroup, name: t('settings.shellTheme'), options: catalog },
        { id: 'editorTheme', ...themeGroup, name: t('settings.editorTheme'),
            options: [{ value: '', label: t('theme.followShell') }, ...catalog] },
        { id: 'density', ...interfaceGroup, name: t('settings.density'),
            options: ['compact', 'comfortable', 'touch'].map(value => ({ value, label: t('density.' + value) })) },
        { id: 'fontFamily', ...interfaceGroup, name: t('settings.fontFamily') },
        ...appearanceRanges.map(([id, min, max]) => ({ id, min, max, ...interfaceGroup, name: t('settings.' + id) })),
        { id: 'reducedMotion', ...interfaceGroup, name: t('settings.reducedMotion') },
        { id: 'userThemes', groupID: 'userThemes', group: t('theme.userThemes'), name: t('theme.import'),
            options: userThemes.items.map(theme => ({ value: theme.id, label: theme.label })) },
    ] as const;
}
