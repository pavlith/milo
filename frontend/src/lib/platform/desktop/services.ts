import { Clipboard, Dialogs, Events } from "@wailsio/runtime";
import { MiloExtensionsChanged } from "../../../../bindings/events";

export const nativeExtensions = {
    connect: () => import("../../../../bindings/github.com/pavlith/milo/modules/extensions/workbench"),
    onChanged: (receive: () => void) => Events.On(MiloExtensionsChanged, receive),
    chooseDirectory: (title: string) =>
        Dialogs.OpenFile({
            Title: title,
            CanChooseDirectories: true,
            CanChooseFiles: false,
            AllowsMultipleSelection: false,
        }),
};
export const copyLogText = (text: string) => Clipboard.SetText(text);
