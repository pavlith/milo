import { Events } from "@wailsio/runtime";
import { MiloExtensionsChanged } from "../../../bindings/events";

export const nativeExtensions = {
    connect: () => import("../../../bindings/github.com/pavlith/milo/services/plugins/workbench"),
    onChanged: (receive: () => void) => Events.On(MiloExtensionsChanged, receive),
};
