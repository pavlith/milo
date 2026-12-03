import { derived, readable, writable } from "svelte/store";
import {
    createTranslator,
    interpolate,
    localePreference,
    normalizeLocale,
    type Locale,
    type LocalePreference,
} from "../../../sdk/typescript/i18n.ts";
import english from "../locale/en.json" with { type: "json" };
import russian from "../locale/ru.json" with { type: "json" };

export type { Locale, LocalePreference };

// Extension strings carry their own fallback and bypass the Core dictionary.
export type LocalizedText = Readonly<{ en: string; ru?: string }>;
export type DisplayText = string | LocalizedText;
export type Translate = (text: DisplayText, ...args: (string | number)[]) => string;

export function createLocaleState(
    device: Pick<Window, "navigator" | "addEventListener" | "removeEventListener">,
    apply: (locale: Locale) => void
) {
    const preference = writable<LocalePreference>("system");
    const system = readable(normalizeLocale(device.navigator.language), (set) => {
        const update = () => set(normalizeLocale(device.navigator.language));
        device.addEventListener("languagechange", update);
        update();
        return () => device.removeEventListener("languagechange", update);
    });
    const language = derived([preference, system], ([mode, locale]) => (mode === "system" ? locale : mode));
    return {
        language,
        setPreference: (value: unknown) => preference.set(localePreference(value)),
        start: () => language.subscribe(apply),
    };
}

const device =
    typeof window === "undefined"
        ? { navigator: { language: "en" } as Navigator, addEventListener() {}, removeEventListener() {} }
        : window;
const state = createLocaleState(device, (locale) => {
    if (typeof document !== "undefined") document.documentElement.lang = locale;
});
export const language = state.language;
export const setLanguagePreference = state.setPreference;
export const startLanguage = state.start;

const translate = createTranslator<string>(english, russian);
export const t = derived(language, (locale): Translate => {
    const core = translate(locale);
    return (text, ...args) =>
        typeof text === "string"
            ? core(text, ...args)
            : interpolate((locale === "ru" ? text.ru : undefined) ?? text.en, ...args);
});

export const dateTime = derived<typeof language, (options?: Intl.DateTimeFormatOptions) => Intl.DateTimeFormat>(
    language,
    (locale) => (options?: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat(locale, options)
);
export const numberFormat = derived<typeof language, (options?: Intl.NumberFormatOptions) => Intl.NumberFormat>(
    language,
    (locale) => (options?: Intl.NumberFormatOptions) => new Intl.NumberFormat(locale, options)
);
