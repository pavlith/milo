import { nativeTasks } from "$lib/platform/desktop/services";
import type { Change, Snapshot } from "../../../../bindings/github.com/pavlith/milo/modules/task/models";
import { backendStore } from "../backend-store";
import { applyTaskChange, taskReconcileInterval } from "./tasks";

export const taskAPI = nativeTasks.connect;

export const tasks = backendStore<Snapshot, Change>(
    async () => {
        const api = await taskAPI();
        return { load: api.List, listen: nativeTasks.onChanged };
    },
    applyTaskChange,
    undefined,
    taskReconcileInterval
);
