import { createDataStore, type DataStoreCall } from "@milo-platform/plugin-ui/data";
import { writable } from "svelte/store";
import { Read, Write } from "../../../../bindings/github.com/pavlith/milo/services/data/workbench";
const call: DataStoreCall = async (method, params, signal) => {
    signal?.throwIfAborted();
    const request = (method === "data.store.read" ? Read : Write)(JSON.stringify(params));
    return JSON.parse(await (signal ? request.cancelOn(signal) : request));
};
export const dataClient = createDataStore(call);
export const catalogRevision = writable(0);
export const invalidateDataCatalog = () => catalogRevision.update((n) => n + 1);

export function snapshot(operation: "save" | "preview" | "restore", signal: AbortSignal) {
    return call<{ Version: number; Collections: number; Databases: string[]; Created: string; Bytes: number } | null>(
        "data.store.write", { operation: "snapshot." + operation, input: {} }, signal
    );
}
