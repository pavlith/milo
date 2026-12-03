import { Clipboard, Dialogs } from "@wailsio/runtime";
import { nativeExtensions as extensionService } from "../extensions";

export const nativeExtensions = {
    ...extensionService,
    chooseDirectory: (title: string) =>
        Dialogs.OpenFile({
            Title: title,
            CanChooseDirectories: true,
            CanChooseFiles: false,
            AllowsMultipleSelection: false,
        }),
};
export const copyLogText = (text: string) => Clipboard.SetText(text);
