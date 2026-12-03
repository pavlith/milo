import { Events } from "@wailsio/runtime";
import { MiloLogChanged } from "../../../../bindings/events";
import type { Change, Snapshot } from "../../../../bindings/github.com/pavlith/milo/modules/logger/models";
import { backendStore } from "../backend-store";
import { applyLogChange } from "./records";

export const loggerAPI = () => import("../../../../bindings/github.com/pavlith/milo/modules/logger/workbench");

export const output = backendStore<Snapshot, Change>(async () => {
    const api = await loggerAPI();
    return { load: api.List, listen: (receive) => Events.On(MiloLogChanged, ({ data }) => receive(data)) };
}, applyLogChange);
