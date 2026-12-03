import { Events } from "@wailsio/runtime";
import {
    MiloActionCatalogChanged,
    MiloLogChanged,
    MiloNotificationChanged,
    MiloSearchCatalogChanged,
    MiloSettingsChanged,
    MiloTaskChanged,
} from "../../../bindings/events";
import type { Change as LogChange } from "../../../bindings/github.com/pavlith/milo/modules/logger/models";
import type { Change as NotificationChange } from "../../../bindings/github.com/pavlith/milo/services/notification/models";
import type { Change as SettingsChange } from "../../../bindings/github.com/pavlith/milo/modules/settings/models";
import type { Change as TaskChange } from "../../../bindings/github.com/pavlith/milo/modules/task/models";

const nativeActions = {
    connect: () => import("../../../bindings/github.com/pavlith/milo/modules/action/workbench"),
    onChanged: (receive: () => void) => Events.On(MiloActionCatalogChanged, receive),
};
const nativeSearch = {
    connect: () => import("../../../bindings/github.com/pavlith/milo/modules/search/workbench"),
    onChanged: (receive: () => void) => Events.On(MiloSearchCatalogChanged, receive),
};
const nativeSettings = {
    connect: () => import("../../../bindings/github.com/pavlith/milo/modules/settings/workbench"),
    onChanged: (receive: (change: SettingsChange) => void) =>
        Events.On(MiloSettingsChanged, ({ data }) => receive(data)),
};
const nativeLog = {
    connect: () => import("../../../bindings/github.com/pavlith/milo/modules/logger/workbench"),
    onChanged: (receive: (change: LogChange) => void) => Events.On(MiloLogChanged, ({ data }) => receive(data)),
};
const nativeNotifications = {
    connect: () => import("../../../bindings/github.com/pavlith/milo/services/notification/workbench"),
    onChanged: (receive: (change: NotificationChange) => void) =>
        Events.On(MiloNotificationChanged, ({ data }) => receive(data)),
};
const nativeTasks = {
    connect: () => import("../../../bindings/github.com/pavlith/milo/modules/task/workbench"),
    onChanged: (receive: (change: TaskChange) => void) => Events.On(MiloTaskChanged, ({ data }) => receive(data)),
};

// Wails Android and desktop both use the same generated binding IDs and events.
export const nativeSystem = {
    actions: nativeActions,
    search: nativeSearch,
    settings: nativeSettings,
    logger: nativeLog,
    notify: nativeNotifications,
    tasks: nativeTasks,
};
export type SystemServices = typeof nativeSystem;
