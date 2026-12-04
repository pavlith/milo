import { createTranslator } from "@milo-platform/extension-ui/i18n";
import english from "./locale/en.json" with { type: "json" };
import russian from "./locale/ru.json" with { type: "json" };

export type GreetingLabel = keyof typeof english;
export const translator = createTranslator(english, russian);
