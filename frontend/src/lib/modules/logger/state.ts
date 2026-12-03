import { nativeLog } from "$lib/platform/desktop/services";
import type { Change, Snapshot } from "../../../../bindings/github.com/pavlith/milo/modules/logger/models";
import { backendStore } from "../backend-store";
import { applyLogChange } from "./records";

export const loggerAPI = nativeLog.connect;

export const output = backendStore<Snapshot, Change>(async () => {
    const api = await loggerAPI();
    return { load: api.List, listen: nativeLog.onChanged };
}, applyLogChange);
