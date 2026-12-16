import { createTranslator, type Locale } from "@milo-platform/plugin-ui/i18n";
import en from "../../locale/en.json";
import ru from "../../locale/ru.json";

export type { Locale };
export const translator = createTranslator(en, ru);
