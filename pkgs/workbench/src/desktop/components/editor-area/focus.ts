import type { EditorManager } from "@milo-platform/workbench/editors/manager";
import { tick } from "svelte";

export async function focusActiveEditor(manager: EditorManager): Promise<void> {
    await tick();
    const { id, activeId } = manager.focusedGroup;
    const group = document.getElementById("editor-group-" + id);
    const tab = activeId && document.getElementById("editor-tab-" + activeId);
    const target = tab && group?.contains(tab) ? tab.querySelector<HTMLElement>("[data-editor-tab-button]") : null;
    (target ?? group?.querySelector<HTMLElement>("[data-editor-actions]"))?.focus({ preventScroll: true });
}
