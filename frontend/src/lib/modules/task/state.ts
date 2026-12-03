import { Events } from "@wailsio/runtime";
import { MiloTaskChanged } from "../../../../bindings/events";
import type { Change, Snapshot } from "../../../../bindings/github.com/pavlith/milo/modules/task/models";
import { backendStore } from "../backend-store";
import { applyTaskChange, taskReconcileInterval } from "./tasks";

export const taskAPI = () => import("../../../../bindings/github.com/pavlith/milo/modules/task/workbench");

export const tasks = backendStore<Snapshot, Change>(
    async () => {
        const api = await taskAPI();
        return { load: api.List, listen: (receive) => Events.On(MiloTaskChanged, ({ data }) => receive(data)) };
    },
    applyTaskChange,
    undefined,
    taskReconcileInterval
);
