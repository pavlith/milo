import type { SystemServices } from "$lib/platform/system";
import { projectService } from "../backend-store";
import { applyLogChange } from "./records";

export const createLogProjection = (service: SystemServices["logger"]) => projectService(service, applyLogChange);
