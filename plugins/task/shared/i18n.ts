import { createTranslator, type Locale, type Translation } from "@milo-platform/plugin-ui/i18n";
import en from "../locale/en.json";
import ru from "../locale/ru.json";

export type { Locale };
export type Key = keyof typeof en;
export type Translate = Translation<Key>;
export const translator = createTranslator(en, ru);
