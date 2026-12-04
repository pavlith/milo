import en from "../locale/en.json";
import ru from "../locale/ru.json";

export type Locale = "en" | "ru";
export type Key = keyof typeof en;
export type Translate = (key: Key) => string;

export function translator(locale: Locale): Translate {
    const dictionary = locale === "ru" ? ru : en;
    return (key) => dictionary[key];
}
