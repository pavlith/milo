import { Clipboard, Dialogs, Events } from "@wailsio/runtime";
import {
    MiloActionCatalogChanged,
    MiloExtensionsChanged,
    MiloLogChanged,
    MiloNotificationChanged,
    MiloSearchCatalogChanged,
    MiloSettingsChanged,
    MiloTaskChanged,
} from "../../../../bindings/events";
import type { Change as LogChange } from "../../../../bindings/github.com/pavlith/milo/modules/logger/models";
import type { Change as NotificationChange } from "../../../../bindings/github.com/pavlith/milo/modules/notify/models";
import type { Change as SettingsChange } from "../../../../bindings/github.com/pavlith/milo/modules/settings/models";
import type { Change as TaskChange } from "../../../../bindings/github.com/pavlith/milo/modules/task/models";

export const nativeActions = {
    connect: () => import("../../../../bindings/github.com/pavlith/milo/modules/action/workbench"),
    onChanged: (receive: () => void) => Events.On(MiloActionCatalogChanged, receive),
};
export const nativeSearch = {
    connect: () => import("../../../../bindings/github.com/pavlith/milo/modules/search/workbench"),
    onChanged: (receive: () => void) => Events.On(MiloSearchCatalogChanged, receive),
};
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
export const nativeSettings = {
    connect: () => import("../../../../bindings/github.com/pavlith/milo/modules/settings/workbench"),
    onChanged: (receive: (change: SettingsChange) => void) =>
        Events.On(MiloSettingsChanged, ({ data }) => receive(data)),
};
export const nativeLog = {
    connect: () => import("../../../../bindings/github.com/pavlith/milo/modules/logger/workbench"),
    onChanged: (receive: (change: LogChange) => void) => Events.On(MiloLogChanged, ({ data }) => receive(data)),
    copy: (text: string) => Clipboard.SetText(text),
};
export const nativeNotifications = {
    connect: () => import("../../../../bindings/github.com/pavlith/milo/modules/notify/workbench"),
    onChanged: (receive: (change: NotificationChange) => void) =>
        Events.On(MiloNotificationChanged, ({ data }) => receive(data)),
};
export const nativeTasks = {
    connect: () => import("../../../../bindings/github.com/pavlith/milo/modules/task/workbench"),
    onChanged: (receive: (change: TaskChange) => void) => Events.On(MiloTaskChanged, ({ data }) => receive(data)),
};
