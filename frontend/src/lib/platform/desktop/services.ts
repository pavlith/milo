import { Browser, Clipboard, Dialogs } from "@wailsio/runtime";
import { nativePlugins as pluginService } from "../plugins";
import { createExternalLinkGate } from "./external-link";

const openExternal = createExternalLinkGate(async (url, owner, locale) => {
    const ru = locale === "ru";
    const open = ru ? "Открыть" : "Open";
    const cancel = ru ? "Отмена" : "Cancel";
    const choice = await Dialogs.Question({
        Title: ru ? "Внешняя ссылка" : "External link",
        Message: `${owner}\n\n${url}\n\n${ru ? "Открыть в системном браузере?" : "Open in the system browser?"}`,
        Buttons: [{ Label: open, IsDefault: false }, { Label: cancel, IsDefault: true }],
    });
    return choice === open;
}, async url => { await Browser.OpenURL(url); });

export const nativePlugins = {
    ...pluginService,
    openExternal,
    chooseDirectory: (title: string) =>
        Dialogs.OpenFile({
            Title: title,
            CanChooseDirectories: true,
            CanChooseFiles: false,
            AllowsMultipleSelection: false,
        }),
};
export const copyLogText = (text: string) => Clipboard.SetText(text);
