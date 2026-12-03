import type { SystemServices } from "$lib/platform/system";
import type { MobileLifecycle } from "$lib/platform/types";
import { projectService } from "../backend-store";
import { applyLogChange } from "./records";

export const createLogProjection = (service: SystemServices["logger"], presentation?: MobileLifecycle) =>
    projectService(service, applyLogChange, undefined, 0, presentation);
