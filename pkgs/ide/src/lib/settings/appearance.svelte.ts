import { createContext } from 'svelte';
import { Preferences, type Settings } from './preferences.svelte';
import { Themes } from './themes.svelte';
import { UserThemes, type ThemeStorage } from './user-themes.svelte';
import { monacoThemePolicy } from '../editor/monaco.svelte';
import { getThemeData } from './theme-data';

/** Host-neutral appearance owner. Profile I/O and native scheme notifications are adapters. */
export class AppearanceRuntime {
    readonly prefs: Preferences;
    readonly themes: Themes;
    readonly userThemes: UserThemes;
    private readonly editorTheme = monacoThemePolicy.register();
    private readonly controller = new AbortController();
    readonly signal = this.controller.signal;
    constructor(
        options: {
            prefs?: Preferences;
            settings?: Partial<Settings>;
            themeStorage?: ThemeStorage;
            events?: import('../core/events').Events;
        } = {}
    ) {
        this.prefs = options.prefs ?? new Preferences();
        this.prefs.update(options.settings ?? {});
        this.themes = new Themes(this.prefs, options.events);
        try {
            this.userThemes = new UserThemes(this.themes, this.prefs, this.signal, options.themeStorage);
        } catch (error) {
            this.themes.dispose();
            this.editorTheme.dispose();
            this.controller.abort();
            throw error;
        }
    }
    activate() {
        this.editorTheme.activate();
    }
    updateEditorTheme() {
        this.editorTheme.update(getThemeData(this.themes.getEditorTheme()));
    }
    get variables() {
        const p = this.prefs;
        return (
            this.themes.variables +
            `;--milo-font-sans:${p.fontFamily};--milo-font-size:${p.uiFontSize}px;` +
            `--milo-icon-compact:${p.iconSize}px;--milo-radius-control:${p.radius}px;--milo-space-1:${p.spacing / 2}px;--milo-space-2:${p.spacing}px;--milo-space-3:${p.spacing * 1.5}px;--milo-space-4:${p.spacing * 2}px;` +
            `--milo-icon-size:${p.iconSize}px;--milo-radius-medium:${p.radius ? p.radius + 1 : 0}px;--milo-radius-surface:${p.radius ? p.radius + 2 : 0}px;` +
            `--milo-space-6:${p.spacing * 3}px;--milo-space-8:${p.spacing * 4}px;--milo-space-12:${p.spacing * 6}px;` +
            (p.reducedMotion
                ? '--milo-motion-fast:0ms;--milo-motion-normal:0ms;--milo-motion-slow:0ms;'
                : '')
        );
    }
    dispose() {
        this.controller.abort();
        this.editorTheme.dispose();
        this.userThemes.dispose();
        this.themes.dispose();
    }
}
export const [useAppearance, provideAppearance] = createContext<AppearanceRuntime>();
