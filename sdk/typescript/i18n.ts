export type Locale = "en" | "ru";
export type LocalePreference = "system" | Locale;
export type TranslationDictionary = Readonly<Record<string, string>>;
export type Translation<K extends string = string> = (key: K, ...args: (string | number)[]) => string;

export function normalizeLocale(value: unknown): Locale {
    return typeof value === "string" && /^ru(?:$|[-_])/i.test(value.trim()) ? "ru" : "en";
}

export function localePreference(value: unknown): LocalePreference {
    return value === "en" || value === "ru" ? value : "system";
}

export function interpolate(template: string, ...args: (string | number)[]): string {
    return template.replace(/{(\d+)}/g, (match, index) => String(args[index] ?? match));
}

export function createTranslator<K extends string>(
    english: Readonly<Record<K, string>>,
    russian: Partial<Readonly<Record<K, string>>> = {},
): (locale: Locale) => Translation<K> {
    return (locale) =>
        (key, ...args) =>
            interpolate(
                (locale === "ru" && Object.hasOwn(russian, key) ? russian[key] : undefined) ??
                    (Object.hasOwn(english, key) ? english[key] : key),
                ...args,
            );
}
