import { appearanceDefaults, appearanceRanges } from './appearance-fields';
import { normalizeDensity, type Density } from '@milo-platform/theme/appearance';
import ru from '../../../assets/locales/ru.json';
import en from '../../../assets/locales/en.json';
import zh from '../../../assets/locales/zh-CN.json';
import ko from '../../../assets/locales/ko-KR.json';
import { SvelteMap } from 'svelte/reactivity';

export interface Locale {
    id: string;
    name: string;
    description?: string;
    inherit?: string;
    source: Record<string, string>;
}
export const locales: Locale[] = [en, ru, zh, ko];
export interface Settings {
    [key: string]: unknown;
    iconTheme: string;
    theme: string;
    editorTheme: string;
    density: Density;
    locale: string;
    fontSize: number;
    fontFamily: string;
    uiFontSize: number;
    iconSize: number;
    radius: number;
    spacing: number;
    reducedMotion: boolean;
    minimap: boolean;
    wrap: boolean;
    activity: boolean;
    status: boolean;
    verticalMenu: boolean;
    menu: boolean;
}
export class Preferences {
    private extra = $state.raw<Record<string, unknown>>({});
    menu = $state(true);
    getSettings(): Settings {
        const { theme, locale, fontSize, minimap, wrap, activity, status, verticalMenu, menu } = this;
        return {
            ...this.extra,
            iconTheme: this.iconTheme,
            theme,
            editorTheme: this.editorTheme,
            density: this.density,
            locale,
            fontSize,
            fontFamily: this.fontFamily,
            uiFontSize: this.uiFontSize,
            iconSize: this.iconSize,
            radius: this.radius,
            spacing: this.spacing,
            reducedMotion: this.reducedMotion,
            minimap,
            wrap,
            activity,
            status,
            verticalMenu,
            menu,
        };
    }
    append(next: Record<string, unknown>) {
        const current = this.getSettings();
        const entries = Object.entries(next).filter(([key]) => !Object.hasOwn(current, key));
        if (entries.length) this.extra = { ...this.extra, ...Object.fromEntries(entries) };
    }
    update(next: Partial<Settings>) {
        this.append(next);
        const extra = { ...this.extra };
        let changed = false;
        for (const key of Object.keys(extra)) {
            if (Object.hasOwn(next, key) && extra[key] !== next[key]) {
                extra[key] = next[key];
                changed = true;
            }
        }
        if (changed) this.extra = extra;
        for (const key of ['activity', 'status', 'menu', 'minimap', 'wrap', 'verticalMenu'] as const) {
            const value = next[key];
            if (typeof value === 'boolean') this[key] = value;
        }
        if (typeof next.fontSize === 'number' && Number.isFinite(next.fontSize))
            this.fontSize = Math.max(10, Math.min(32, Math.round(next.fontSize)));
        if (
            typeof next.fontFamily === 'string' &&
            next.fontFamily.trim().length > 0 && next.fontFamily.length <= 200 &&
            /^[\p{L}\p{N}_ ,"'-]+$/u.test(next.fontFamily)
        )
            this.fontFamily = next.fontFamily;
        for (const [key, min, max] of appearanceRanges) {
            const value = next[key];
            if (typeof value === 'number' && Number.isFinite(value))
                this[key] = Math.max(min, Math.min(max, value));
        }
        if (typeof next.reducedMotion === 'boolean') this.reducedMotion = next.reducedMotion;
        if (typeof next.iconTheme === 'string' && next.iconTheme) this.iconTheme = next.iconTheme;
        if (typeof next.editorTheme === 'string') this.editorTheme = next.editorTheme;
        const density = normalizeDensity(next.density);
        if (density) this.density = density;
        if (typeof next.theme === 'string' && next.theme) this.theme = next.theme;
        if (typeof next.locale === 'string' && next.locale) this.locale = next.locale;
    }
    iconTheme = $state('vs-minimal');
    theme = $state('vs-dark');
    editorTheme = $state(appearanceDefaults.editorTheme);
    density = $state<Density>(appearanceDefaults.density);
    constructor(private onLocale?: (previous: string, next: string) => void) {}
    private language = $state('en');
    get locale() {
        return this.language;
    }
    set locale(id: string) {
        const previous = this.language;
        if (previous === id) return;
        this.language = id;
        this.onLocale?.(previous, id);
    }
    fontSize = $state(14);
    fontFamily = $state(appearanceDefaults.fontFamily);
    uiFontSize = $state(appearanceDefaults.uiFontSize);
    iconSize = $state(appearanceDefaults.iconSize);
    radius = $state(appearanceDefaults.radius);
    spacing = $state(appearanceDefaults.spacing);
    reducedMotion = $state<boolean>(appearanceDefaults.reducedMotion);
    minimap = $state(false);
    wrap = $state(false);
    activity = $state(true);
    status = $state(true);
    verticalMenu = $state(false);
    packs = new SvelteMap<string, Locale>(locales.map((item) => [item.id, item] as const));
    languages = $derived([...this.packs.values()]);
    setLocale(id: string) {
        if (!this.packs.has(id)) return false;
        this.locale = id;
        return true;
    }
    t(key: string, fallback?: string) {
        const visited = new Set<string>();
        let pack = this.packs.get(this.locale);
        while (pack && !visited.has(pack.id)) {
            visited.add(pack.id);
            if (Object.hasOwn(pack.source, key)) return pack.source[key];
            pack = pack.inherit ? this.packs.get(pack.inherit) : undefined;
        }
        return (en.source as Record<string, string>)[key] ?? fallback ?? key;
    }
}
