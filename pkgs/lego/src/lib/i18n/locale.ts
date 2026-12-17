import { Preferences, locales, type Locale } from '../settings/preferences.svelte';
import { APP_PREFIX } from '../common/const';
import type { LiteralUnion } from '../typings';
import type { Events } from '../core/events';
export type LocaleSourceIdType = (typeof import('../../../assets/locales/en.json'))['source'];
export type LocaleKey = LiteralUnion<keyof LocaleSourceIdType, string>;
export interface ILocalizeProps {
    sourceKey: LocaleKey;
    defaultValue?: string;
    args?: (string | number)[];
}
export type ILocale = Omit<Locale, 'source'> & {
    source: Record<string, string> | ReadonlyMap<string, string>;
};
export const BuiltInLocales = locales;
export const BuiltInId = 'en';
export const BuiltInDefault = locales.find((item) => item.id === BuiltInId)!;
export const STORE_KEY = APP_PREFIX + '.localeId';
export const DEFAULT_LOCALE_ID = APP_PREFIX + '.defaultLocaleId';
export enum LocalizationEvent {
    OnChange = 'localization.onchange',
}
export function normalizeLocale(item: ILocale): Locale {
    const source = item.source;
    if (typeof source.get !== 'function') return item as Locale;
    return { ...item, source: Object.fromEntries(source as ReadonlyMap<string, string>) };
}
export class LocaleService {
    private listeners = new Set<(prev: string, next: string) => void>();
    constructor(
        private prefs = new Preferences(),
        private events?: Events
    ) {}
    initialize(items: ILocale[], id = BuiltInId) {
        this.prefs.packs.clear();
        this.addLocales([...locales, ...items]);
        if (!this.setCurrentLocale(id)) this.setCurrentLocale(BuiltInId);
    }
    reset() {
        this.initialize([]);
    }
    getLocales = () => this.prefs.languages;
    getLocale = (id: string | null) => (id === null ? undefined : this.prefs.packs.get(id));
    getCurrentLocale = () => this.getLocale(this.prefs.locale);
    addLocales = (items: ILocale[]) => {
        for (const item of items) this.prefs.packs.set(item.id, normalizeLocale(item));
    };
    removeLocale = (id: string) => {
        if (id === BuiltInId) return;
        const previous = this.getLocale(id);
        if (this.prefs.locale === id) this.setCurrentLocale(BuiltInId);
        this.prefs.packs.delete(id);
        return previous;
    };
    onChange = (callback: (previous: string, next: string) => void) => {
        if (this.events) return this.events.on('locale', callback);
        this.listeners.add(callback);
        return () => {
            this.listeners.delete(callback);
        };
    };
    setCurrentLocale = (id: string) => {
        const previous = this.prefs.locale;
        if (!this.prefs.setLocale(id)) return false;
        if (previous !== id) this.listeners.forEach((callback) => callback(previous, id));
        return true;
    };
    localize = (key: LocaleKey, fallback?: string, ...args: (string | number)[]) => {
        let i = 0;
        return this.prefs
            .t(key, fallback)
            .replace(/\$\{[^}]+\}/g, (token) => String(args[i++] ?? token));
    };
}
export type ILocaleService = Pick<LocaleService, keyof LocaleService>;
export const defaultLocaleService = new LocaleService();
export const localize = defaultLocaleService.localize;
