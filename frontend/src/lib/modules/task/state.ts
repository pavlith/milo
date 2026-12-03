import type { SystemServices } from "$lib/platform/system";
import type { MobileLifecycle } from "$lib/platform/types";
import { projectService } from "../backend-store";
import { applyTaskChange, taskReconcileInterval } from "./tasks";

export const createTaskProjection = (service: SystemServices["tasks"], presentation?: MobileLifecycle) =>
    projectService(service, applyTaskChange, undefined, taskReconcileInterval, presentation);
