import type { editor } from 'monaco-editor';
import { builtInThemes, type ColorTheme } from './themes.svelte';

/** VS Code-style theme input, normalized by getThemeData. */
export interface ThemeSource {
    id: string;
    label: string;
    uiTheme?: string;
    type?: 'dark' | 'light' | 'hc';
    colors?: Record<string, string>;
    tokenColors?: { name?: string; scope?: string | string[]; settings?: { foreground?: string; fontStyle?: string } }[];
}

const hex = /^#(?:[\da-f]{3}|[\da-f]{4}|[\da-f]{6}|[\da-f]{8})$/i;

export function convertToCSSVars(colors: Record<string, string>, selector = ':root') {
    const declarations = Object.entries(colors)
        .filter(([id, value]) => /^[a-z][\w.-]*$/i.test(id) && hex.test(value))
        .map(([id, value]) => `--${id.replaceAll('.', '-')}: ${value};`);
    return `${selector} { ${declarations.join(' ')} }`;
}

export function getThemeData(theme: ThemeSource | ColorTheme): editor.IStandaloneThemeData {
    const base =
        theme.uiTheme === 'vs' || theme.uiTheme === 'hc-black' || theme.uiTheme === 'hc-light'
            ? theme.uiTheme
            : 'type' in theme && theme.type === 'light'
              ? 'vs'
              : 'type' in theme && theme.type === 'hc'
                ? 'hc-black'
                : 'vs-dark';
    const fallbackId = base === 'vs' ? 'lightVS' : base === 'hc-black' ? 'hcBlack' : 'darkVS';
    const fallback =
        base === 'hc-light' ? undefined : builtInThemes.find((item) => item.id === fallbackId);
    const colors = Object.fromEntries(
        Object.entries({ ...fallback?.colors, ...theme.colors }).filter(([, color]) => hex.test(color))
    );
    const rules: editor.ITokenThemeRule[] = [...(fallback?.rules ?? [])];
    if ('rules' in theme && theme.rules) rules.push(...theme.rules);
    if ('tokenColors' in theme) {
        for (const tokenColor of theme.tokenColors ?? []) {
            const scope = tokenColor.scope;
            if (!scope) continue;
            const settings = tokenColor.settings as
                { foreground?: string; fontStyle?: string } | undefined;
            for (const token of Array.isArray(scope) ? scope : scope.split(',')) {
                rules.push({
                    token: token.trim(),
                    foreground:
                        settings?.foreground && hex.test(settings.foreground)
                            ? settings.foreground.slice(1)
                            : undefined,
                    fontStyle: settings?.fontStyle,
                });
            }
        }
    }
    return { base, colors, rules, inherit: true };
}
