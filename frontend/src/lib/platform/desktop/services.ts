import { Clipboard, Dialogs } from "@wailsio/runtime";
import { nativePlugins as pluginService } from "../plugins";

export const nativePlugins = {
    ...pluginService,
    chooseDirectory: (title: string) =>
        Dialogs.OpenFile({
            Title: title,
            CanChooseDirectories: true,
            CanChooseFiles: false,
            AllowsMultipleSelection: false,
        }),
};
export const copyLogText = (text: string) => Clipboard.SetText(text);
