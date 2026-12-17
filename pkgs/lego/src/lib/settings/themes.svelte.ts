import type { editor } from 'monaco-editor';
import { SvelteMap } from 'svelte/reactivity';
import type { Preferences } from './preferences.svelte';
import monokai from '../../../assets/themes/monokai-color-theme.json';
import darcula from '../../../assets/themes/darcula-color-theme.json';
import github from '../../../assets/themes/github-plus-theme.json';
import pale from '../../../assets/themes/palenight.json';
import italic from '../../../assets/themes/palenight-italic.json';
import mild from '../../../assets/themes/palenight-mild-contrast.json';
import operator from '../../../assets/themes/palenight-operator.json';
import dark from '../../../assets/themes/dark_plus.json';
import light from '../../../assets/themes/light_plus.json';

import darkBase from '../../../assets/themes/dark_defaults.json';
import lightBase from '../../../assets/themes/light_defaults.json';
import hcBase from '../../../assets/themes/hc_black_defaults.json';
import darkVS from '../../../assets/themes/dark_vs.json';
import lightVS from '../../../assets/themes/light_vs.json';
import hcBlack from '../../../assets/themes/hc_black.json';
const custom = {
    monokai,
    darcula,
    github,
    pale,
    italic,
    mild,
    operator,
    dark: inherit(darkBase, darkVS, dark),
    light: inherit(lightBase, lightVS, light),
    darkVS: inherit(darkBase, darkVS),
    lightVS: inherit(lightBase, lightVS),
    hcBlack: inherit(hcBase, hcBlack),
};
function inherit(...sources: Theme[]): Theme {
    return {
        colors: Object.assign({}, ...sources.map((source) => source.colors)),
        tokenColors: sources.flatMap((source) => source.tokenColors ?? []),
    };
}
export interface ColorTheme {
    id: string;
    label: string;
    uiTheme: editor.BuiltinTheme;
    colors?: Record<string, string>;
    rules?: editor.ITokenThemeRule[];
}
const defaults: ColorTheme[] = [
    { id: 'vs-dark', label: 'Dark', uiTheme: 'vs-dark' },
    { id: 'vs', label: 'Light', uiTheme: 'vs' },
    { id: 'hc-black', label: 'High Contrast', uiTheme: 'hc-black' },
];
type Theme = {
    colors?: Record<string, unknown>;
    tokenColors?: {
        scope?: string | string[];
        settings?: { foreground?: string; fontStyle?: string };
    }[];
};
for (const [id, data] of Object.entries(custom)) {
    const theme = data as Theme;
    const colors: Record<string, string> = {};
    for (const [key, value] of Object.entries(theme.colors ?? {})) {
        if (typeof value === 'string' && /^#[a-f0-9]{3,8}$/i.test(value)) colors[key] = value;
    }
    const rules: editor.ITokenThemeRule[] = [];
    for (const { scope, settings } of theme.tokenColors ?? []) {
        if (!scope || !settings) continue;
        for (const token of Array.isArray(scope) ? scope : scope.split(',')) {
            if (settings.foreground && !/^#[a-f0-9]{6}([a-f0-9]{2})?$/i.test(settings.foreground))
                continue;
            rules.push({
                token: token.trim(),
                foreground: settings.foreground?.slice(1),
                fontStyle: settings.fontStyle,
            });
        }
    }
    defaults.push({
        id,
        label:
            (
                {
                    dark: 'Default Dark+',
                    light: 'Default Light+',
                    darkVS: 'Visual Studio Dark',
                    lightVS: 'Visual Studio Light',
                    hcBlack: 'Default High Contrast',
                    github: 'GitHub Plus',
                    monokai: 'Monokai',
                    darcula: 'Darcula',
                    pale: 'Palenight',
                    italic: 'Palenight Italic',
                    operator: 'Palenight Operator',
                    mild: 'Palenight Mild Contrast',
                } as Record<string, string>
            )[id] ?? id,
        uiTheme:
            id === 'hcBlack'
                ? 'hc-black'
                : ['github', 'light', 'lightVS'].includes(id)
                  ? 'vs'
                  : 'vs-dark',
        colors,
        rules,
    });
}
export const builtInThemes: readonly ColorTheme[] = defaults;
export class Themes {
    registry = new SvelteMap<string, ColorTheme>(defaults.map((theme) => [theme.id, theme] as const));
    constructor(
        private prefs: Preferences,
        private events?: import('../core/events').Events
    ) {}
    onChange(callback: (theme: ColorTheme) => void) {
        return this.events?.on('theme', callback);
    }
    reload() {
        const theme = this.getColorTheme();
        this.registry.set(theme.id, { ...theme });
    }
    getThemes() {
        return [...this.registry.values()];
    }
    getThemeById(id: string) {
        return this.registry.get(id);
    }
    getColorTheme() {
        return this.registry.get(this.prefs.theme) ?? defaults[0];
    }
    getColorThemeMode() {
        return this.getColorTheme().uiTheme === 'vs' ? 'light' : 'dark';
    }
    addThemes(input: ColorTheme | ColorTheme[]) {
        for (const theme of Array.isArray(input) ? input : [input]) {
            if (this.registry.has(theme.id)) throw Error('Duplicate theme: ' + theme.id);
            this.registry.set(theme.id, theme);
        }
    }
    updateTheme(theme: ColorTheme) {
        if (!this.registry.has(theme.id)) throw Error('Unknown theme: ' + theme.id);
        this.registry.set(theme.id, { ...theme });
    }
    setTheme(id: string) {
        if (!this.registry.has(id)) return false;
        this.prefs.theme = id;
        return true;
    }
    reset() {
        this.registry.clear();
        for (const theme of defaults) this.registry.set(theme.id, theme);
        this.prefs.theme = 'vs-dark';
    }
    variables = $derived.by(() => {
        const theme = this.getColorTheme();
        const colors = theme.colors ?? {};
        const light = theme.uiTheme === 'vs';
        const background =
            colors['editor.background'] ??
            (light ? '#fff' : theme.uiTheme === 'hc-black' ? '#000' : '#1e1e1e');
        const foreground = colors['editor.foreground'] ?? (light ? '#262933' : '#dedfe4');
        const side = colors['sideBar.background'] ?? (light ? '#f4f5f7' : '#191b20');
        const bar = colors['activityBar.background'] ?? (light ? '#edeff2' : '#16181c');
        const selection = colors['list.activeSelectionBackground'] ?? (light ? '#c9e6ff' : '#24374a');
        const values = {
            '--ide-editor': background,
            '--ide-bar': bar,
            '--ide-side': side,
            '--color-background': side,
            '--color-foreground': foreground,
            '--color-border': colors['panel.border'] ?? (light ? '#cdd2db' : '#32343a'),
            '--color-muted': colors['list.hoverBackground'] ?? (light ? '#e1e5eb' : '#30333c'),
            '--color-accent': selection,
            '--color-accent-foreground': colors['list.activeSelectionForeground'] ?? foreground,
            '--color-input': colors['input.border'] ?? (light ? '#b8bfcc' : '#424752'),
            '--ide-secondary': light ? '#515765' : '#a6abb4',
            '--ide-link': light ? '#005ba3' : '#7dd3fc',
        };
        return Object.entries(values)
            .filter(([, color]) => /^#[a-f0-9]{3,8}$/i.test(color))
            .map(([key, color]) => key + ':' + color)
            .join(';');
    });
}
