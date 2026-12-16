import { parseResourceRef } from "@milo-platform/plugin-ui/resource";
import type { ActionRegistry, Reference } from "@milo-platform/workbench/actions/registry";

export const knowledgeOwner = "milo.knowledge";
export const graphEditorID = "milo.knowledge.graph";
export const openGraphID = "milo.knowledge.open-graph";
export const globalGraphEditorID = "milo.knowledge.global-graph";
export const openGlobalGraphID = "milo.knowledge.open-global-graph";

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

/** All Knowledge views use the same trusted Workbench action route. */
export function graphNavigation(actions: Pick<ActionRegistry, "invoke">) {
    async function open(address?: string, signal?: AbortSignal) {
        signal?.throwIfAborted();
        const accepted = await actions.invoke(graphAction(address), knowledgeOwner, { signal });
        signal?.throwIfAborted();
        if (!accepted) throw Error("Graph unavailable");
    }
    return {
        local: (address: string, signal?: AbortSignal) => open(address, signal),
        global: (signal?: AbortSignal) => open(undefined, signal),
    };
}
