import type { EditorManager } from "./manager.ts";
import { activeTab, type EditorInput, type EditorTab } from "./model.ts";

export type ObjectEditorPlacement = "current" | "beside" | "reuse-resource";

/** Resolve an owned editor through the existing registry and manager.
 * The caller must already have authorized access to the resource.
 */
export function openObjectEditor(
    manager: EditorManager,
    ownerId: string,
    input: EditorInput,
    placement: ObjectEditorPlacement = "current"
): EditorTab | undefined {
    if (!ownerId || manager.registry.get(input.editorTypeId)?.ownerId !== ownerId) return;
    if (placement === "beside") return manager.openBeside(input);
    if (placement === "reuse-resource" && input.resource) {
        const existing = manager.state.groups.find(group =>
            group.tabs.some(tab => tab.editorTypeId === input.editorTypeId && tab.resource === input.resource)
        );
        const current = manager.state.groups.find(group => activeTab(group)?.editorTypeId === input.editorTypeId);
        return manager.open(input, { groupId: (existing ?? current)?.id });
    }
    return manager.open(input);
}
