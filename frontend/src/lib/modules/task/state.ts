import type { SystemServices } from "$lib/platform/system";
import { projectService } from "../backend-store";
import { applyTaskChange, taskReconcileInterval } from "./tasks";

export const createTaskProjection = (service: SystemServices["tasks"]) =>
    projectService(service, applyTaskChange, undefined, taskReconcileInterval);
