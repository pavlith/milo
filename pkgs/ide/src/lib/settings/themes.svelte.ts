import { getThemeData } from './theme-data';
import { themeColorsStyle } from '@milo-platform/theme/resolver';
import type { editor } from 'monaco-editor';
import { SvelteMap } from 'svelte/reactivity';
import type { Preferences } from './preferences.svelte';
import { ThemeRegistry, type ThemeLoader } from '@milo-platform/theme/registry';
export interface ColorTheme {
    id: string;
    label: string;
    uiTheme: editor.BuiltinTheme;
    colors?: Record<string, string>;
    rules?: editor.ITokenThemeRule[];
    load?: ThemeLoader<ColorTheme>;
}
const defaults: ColorTheme[] = [
    { id: 'vs-dark', label: 'Dark', uiTheme: 'vs-dark' },
    { id: 'vs', label: 'Light', uiTheme: 'vs' },
    { id: 'system', label: 'System', uiTheme: 'vs-dark' },
    { id: 'hc-black', label: 'High Contrast', uiTheme: 'hc-black' },
];
function lazy(
    id: string,
    label: string,
    uiTheme: editor.BuiltinTheme,
    load: () => Promise<{ colors?: Record<string, unknown>; tokenColors?: unknown[] }>
) {
    defaults.push({
        id,
        label,
        uiTheme,
        load: async () => {
            const data = await load();
            const normalized = getThemeData({
                id,
                label,
                uiTheme,
                ...data,
            } as import('./theme-data').ThemeSource);
            return { colors: normalized.colors, rules: normalized.rules };
        },
    });
}
function inherit(...sources: { colors?: Record<string, unknown>; tokenColors?: unknown[] }[]) {
    return {
        colors: Object.assign({}, ...sources.map((source) => source.colors)),
        tokenColors: sources.flatMap((source) => source.tokenColors ?? []),
    };
}
lazy(
    'monokai',
    'Monokai',
    'vs-dark',
    async () => (await import('../../../assets/themes/monokai-color-theme.json')).default
);
lazy(
    'darcula',
    'Darcula',
    'vs-dark',
    async () => (await import('../../../assets/themes/darcula-color-theme.json')).default
);
lazy(
    'github',
    'GitHub Plus',
    'vs',
    async () => (await import('../../../assets/themes/github-plus-theme.json')).default
);
lazy(
    'pale',
    'Palenight',
    'vs-dark',
    async () => (await import('../../../assets/themes/palenight.json')).default
);
lazy(
    'italic',
    'Palenight Italic',
    'vs-dark',
    async () => (await import('../../../assets/themes/palenight-italic.json')).default
);
lazy(
    'mild',
    'Palenight Mild Contrast',
    'vs-dark',
    async () => (await import('../../../assets/themes/palenight-mild-contrast.json')).default
);
lazy(
    'operator',
    'Palenight Operator',
    'vs-dark',
    async () => (await import('../../../assets/themes/palenight-operator.json')).default
);
const darkVS = async () =>
    inherit(
        (await import('../../../assets/themes/dark_defaults.json')).default,
        (await import('../../../assets/themes/dark_vs.json')).default
    );
const lightVS = async () =>
    inherit(
        (await import('../../../assets/themes/light_defaults.json')).default,
        (await import('../../../assets/themes/light_vs.json')).default
    );
lazy('darkVS', 'Visual Studio Dark', 'vs-dark', darkVS);
lazy('lightVS', 'Visual Studio Light', 'vs', lightVS);
lazy('dark', 'Default Dark+', 'vs-dark', async () =>
    inherit(await darkVS(), (await import('../../../assets/themes/dark_plus.json')).default)
);
lazy('light', 'Default Light+', 'vs', async () =>
    inherit(await lightVS(), (await import('../../../assets/themes/light_plus.json')).default)
);
lazy('hcBlack', 'Default High Contrast', 'hc-black', async () =>
    inherit(
        (await import('../../../assets/themes/hc_black_defaults.json')).default,
        (await import('../../../assets/themes/hc_black.json')).default
    )
);
export const builtInThemes: readonly ColorTheme[] = defaults;

export class Themes {
    private readonly catalog = new ThemeRegistry<ColorTheme>(new SvelteMap());
    systemDark = $state(true);
    constructor(
        private prefs: Preferences,
        private events?: import('../core/events').Events
    ) {
        for (const theme of defaults) this.registerTheme(theme);
    }
    onChange(callback: (theme: ColorTheme) => void) {
        return this.events?.on('theme', callback);
    }
    reload() {
        const theme = this.getColorTheme();
        this.updateTheme({ ...theme });
    }
    getThemes() {
        return [...this.catalog.values()];
    }
    getThemeById(id: string) {
        return this.catalog.get(id);
    }
    private resolve(id: string) {
        return (
            this.catalog.get(id === 'system' ? (this.systemDark ? 'vs-dark' : 'vs') : id) ?? defaults[0]
        );
    }
    getColorTheme() {
        return this.resolve(this.prefs.theme);
    }
    getEditorTheme() {
        return this.resolve(this.prefs.editorTheme || this.prefs.theme);
    }
    getColorThemeMode() {
        const base = this.getColorTheme().uiTheme;
        return base === 'vs' || base === 'hc-light' ? 'light' : 'dark';
    }
    isRegistered(theme: ColorTheme) {
        return this.catalog.isRegistered(theme);
    }
    registerTheme(theme: ColorTheme) {
        if (theme.id.startsWith('user:')) throw Error('Reserved user theme namespace');
        return this.catalog.register(theme, theme.load);
    }
    registerUserTheme(theme: ColorTheme) {
        if (!theme.id.startsWith('user:')) throw Error('Invalid user theme namespace');
        return this.catalog.register(theme);
    }
    addThemes(input: ColorTheme | ColorTheme[]) {
        for (const theme of Array.isArray(input) ? input : [input]) this.registerTheme(theme);
    }
    updateTheme(theme: ColorTheme) {
        this.catalog.update({ ...theme }, theme.load);
    }
    setTheme(id: string) {
        if (!this.catalog.has(id)) return false;
        this.prefs.theme = id;
        return true;
    }
    async loadSelected() {
        const ids = new Set([this.prefs.theme, this.prefs.editorTheme || this.prefs.theme]);
        await Promise.all(
            [...ids].filter((id) => this.catalog.has(id)).map((id) => this.catalog.load(id))
        );
    }
    observeSystem(media: Pick<MediaQueryList, 'matches' | 'addEventListener' | 'removeEventListener'>) {
        const update = () => {
            this.systemDark = media.matches;
        };
        update();
        media.addEventListener('change', update);
        return () => media.removeEventListener('change', update);
    }
    reset() {
        this.prefs.theme = 'vs-dark';
        this.prefs.editorTheme = '';
    }
    dispose() {
        this.catalog.clear();
    }
    variables = $derived.by(() => {
        const theme = this.getColorTheme();
        return (
            themeColorsStyle({
                mode:
                    theme.uiTheme === 'vs' || theme.uiTheme === 'hc-light'
                        ? 'light'
                        : theme.uiTheme === 'hc-black'
                          ? 'high-contrast'
                          : 'dark',
                colors: theme.colors,
            }) +
            ';color-scheme:' +
            this.getColorThemeMode()
        );
    });
}
