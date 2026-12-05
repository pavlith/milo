import { Events } from "@wailsio/runtime";
import { MiloPluginsChanged } from "../../../bindings/events";

export const nativePlugins = {
    connect: () => import("../../../bindings/github.com/pavlith/milo/services/plugins/workbench"),
    onChanged: (receive: () => void) => Events.On(MiloPluginsChanged, receive),
};
