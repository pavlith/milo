import { readable } from "svelte/store";
import english from "../locale/en.json";

type Translation = (key: string, ...args: Array<string | number>) => string;
type Locale = Partial<Record<keyof typeof english, string>>;

const translate =
    (locale: Locale = {}): Translation =>
    (key, ...args) => {
        const id = key as keyof typeof english;
        return (locale[id] ?? english[id] ?? key).replace(/{(\d+)}/g, (match, index) => String(args[index] ?? match));
    };

const locales = import.meta.glob<Locale>(["../locale/*.json", "!../locale/en.json"], { import: "default" });

const browserLanguage = () => navigator.language.split("-")[0];

export const language = readable(browserLanguage(), (set) => {
    const update = () => set(browserLanguage());
    window.addEventListener("languagechange", update);
    update();
    return () => window.removeEventListener("languagechange", update);
});

export const t = readable(translate(), (set) => {
    let revision = 0;
    const unsubscribe = language.subscribe((language) => {
        const request = ++revision;
        const load = locales[`../locale/${language}.json`];
        if (!load) {
            set(translate());
            return;
        }
        void load().then((locale) => {
            if (request === revision) set(translate(locale));
        }).catch(() => {
            if (request === revision) set(translate());
        });
    });
    return () => {
        revision++;
        unsubscribe();
    };
});
