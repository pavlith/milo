import type { EditorManager } from "@pavlith/ide/runtime/editors/manager";
import { tick } from "svelte";

export async function focusActiveEditor(manager: EditorManager, onlyIfUnfocused = false): Promise<void> {
    await tick();
    if (onlyIfUnfocused && document.activeElement !== document.body) return;
    const { id, activeId } = manager.focusedGroup;
    const group = document.getElementById("editor-group-" + manager.instanceId + "-" + id);
    const target = activeId ? group?.querySelector<HTMLElement>('[data-editor-tab-button="' + CSS.escape(activeId) + '"]') : null;
    (target ?? group?.querySelector<HTMLElement>("[data-editor-actions]"))?.focus({ preventScroll: true });
}
