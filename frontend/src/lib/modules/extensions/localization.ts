import type { Dictionaries } from "../../../../bindings/github.com/pavlith/milo/sdk/go/protocol/models.ts";
import type { LocalizedText } from "../../i18n.ts";

export function extensionText(
    dictionaries: Dictionaries | undefined,
    key: string | undefined,
    fallback = ""
): LocalizedText {
    function lookup(locale: string) {
        const dictionary = dictionaries?.[locale];
        return key && dictionary && Object.hasOwn(dictionary, key) ? dictionary[key] : undefined;
    }
    return { en: lookup("en") ?? fallback, ru: lookup("ru") };
}

export function extensionName({
    manifest,
    dictionaries,
}: {
    manifest: { name: string; nameKey?: string };
    dictionaries?: Dictionaries;
}): LocalizedText {
    return extensionText(dictionaries, manifest.nameKey, manifest.name);
}
