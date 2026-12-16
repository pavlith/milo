import { parseResourceRef } from "@milo-platform/plugin-ui/resource";
import type { ActionRegistry, Reference } from "@milo-platform/workbench/actions/registry";

export const graphOwner = "milo.graph";
export const graphEditorID = "milo.graph.graph";
export const openGraphID = "milo.graph.open-graph";
export const globalGraphEditorID = "milo.graph.global-graph";
export const openGlobalGraphID = "milo.graph.open-global-graph";

export function graphEditorTarget(address?: string) {
    if (address === undefined) return { editorTypeId: globalGraphEditorID };
    if (!parseResourceRef(address)) throw Error("Invalid resource address");
    return { editorTypeId: graphEditorID, resource: address };
}

export function graphAction(address?: string): Reference {
    if (address === undefined) return { id: openGlobalGraphID };
    if (!parseResourceRef(address)) throw Error("Invalid resource address");
    return { id: openGraphID, args: { resource: address } };
}

/** All Graph views use the same trusted Workbench action route. */
export function graphNavigation(actions: Pick<ActionRegistry, "invoke">) {
    async function open(address?: string, signal?: AbortSignal) {
        signal?.throwIfAborted();
        const accepted = await actions.invoke(graphAction(address), graphOwner, { signal });
        signal?.throwIfAborted();
        if (!accepted) throw Error("Graph unavailable");
    }
    return {
        local: (address: string, signal?: AbortSignal) => open(address, signal),
        global: (signal?: AbortSignal) => open(undefined, signal),
    };
}
