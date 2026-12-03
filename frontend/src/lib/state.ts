import { EditorManager } from "./editors/manager.ts";
import type { EditorInput, EditorWorkspace } from "./editors/model.ts";
import { asRecord, restoreEditorWorkspace, serializeEditorWorkspace } from "./editors/persistence.ts";
import type { EditorRegistry } from "./editors/registry.ts";

export const workbenchStorageKey = "milo.workbench";
const workspaceVersion = 3;

export const paneDefaults = {
    primary: { size: 20, min: 12, max: 36 },
    secondary: { size: 22, min: 12, max: 36 },
    panel: { size: 26, min: 16, max: 60 },
} as const;

export type ResizableRegion = keyof typeof paneDefaults;

export function restoreWorkbench(
    value: unknown,
    registry: EditorRegistry,
    defaultEditor?: EditorInput
): EditorWorkspace {
    const input = asRecord(value);
    const restored = input.version === workspaceVersion && restoreEditorWorkspace(input.editor, registry);
    if (restored) return restored;
    const manager = new EditorManager(registry);
    if (defaultEditor) manager.open(defaultEditor);
    return manager.state;
}

export function loadWorkbench(registry: EditorRegistry, defaultEditor: EditorInput) {
    let saved: unknown;
    try {
        saved = JSON.parse(localStorage.getItem(workbenchStorageKey) ?? "null");
    } catch {
        // Unavailable storage and malformed JSON both use the default workspace.
    }
    return restoreWorkbench(saved, registry, defaultEditor);
}

export function saveWorkbench(workspace: EditorWorkspace, registry: EditorRegistry) {
    try {
        localStorage.setItem(
            workbenchStorageKey,
            JSON.stringify({ version: workspaceVersion, editor: serializeEditorWorkspace(workspace, registry) })
        );
    } catch {
        // Keep the current session usable when storage is unavailable.
    }
}
