import { Browser, Clipboard, Dialogs } from "@wailsio/runtime";
import { nativePlugins as pluginService } from "../plugins";
import { createExternalLinkGate } from "./external-link";

let linkConfirmationPending = false;
async function confirmLink(url: string, owner: string, locale: "en" | "ru", metadata = false): Promise<boolean> {
    if (linkConfirmationPending) return false;
    linkConfirmationPending = true;
    try {
    const ru = locale === "ru";
    const open = metadata ? (ru ? "Получить" : "Fetch") : (ru ? "Открыть" : "Open");
    const cancel = ru ? "Отмена" : "Cancel";
    const choice = await Dialogs.Question({
        Title: metadata ? (ru ? "Метаданные ссылки" : "Link metadata") : (ru ? "Внешняя ссылка" : "External link"),
        Message: `${owner}\n\n${url}\n\n${metadata ? (ru ? "Отправить HTTPS-запрос этому сайту?" : "Send an HTTPS request to this website?") : (ru ? "Открыть в системном браузере?" : "Open in the system browser?")}`,
        Buttons: [{ Label: open, IsDefault: false }, { Label: cancel, IsDefault: true }],
    });
    return choice === open;
    } finally { linkConfirmationPending = false; }
}
const openExternal = createExternalLinkGate((url, owner, locale) => confirmLink(url, owner, locale), async url => { await Browser.OpenURL(url); });

export const nativePlugins = {
    ...pluginService,
    openExternal,
    confirmMetadata: (url: string, owner: string, locale: "en" | "ru") => confirmLink(url, owner, locale, true),
    chooseDirectory: (title: string) =>
        Dialogs.OpenFile({
            Title: title,
            CanChooseDirectories: true,
            CanChooseFiles: false,
            AllowsMultipleSelection: false,
        }),
};
export const copyLogText = (text: string) => Clipboard.SetText(text);
