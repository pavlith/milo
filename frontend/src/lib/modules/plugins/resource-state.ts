import { parseResourceRef } from "@milo-platform/plugin-ui/resource";
import type { EditorTab } from "@milo-platform/workbench/editors/model";

/** Report only status, across all owned tabs, including inactive groups/tabs. */
export function resourceTabStatus(
    groups: readonly { tabs: readonly Pick<EditorTab, "ownerId" | "editorTypeId" | "resource" | "dirty">[] }[],
    owner: string,
    editor: string,
    resource: string
) {
    const tabs = groups
        .flatMap((group) => group.tabs)
        .filter((tab) => tab.ownerId === owner && tab.editorTypeId === editor && tab.resource === resource);
    return { open: tabs.length > 0, dirty: tabs.some((tab) => tab.dirty) };
}
export function ownedGraphAddress(owner: string, address: unknown): address is string {
    return typeof address === "string" && parseResourceRef(address)?.owner === owner;
}
