import { EditorManager } from "./editors/manager.ts";
import type { EditorInput, EditorWorkspace } from "./editors/model.ts";
import { asRecord, restoreEditorWorkspace, serializeEditorWorkspace } from "./editors/persistence.ts";
import type { EditorRegistry } from "./editors/registry.ts";
import type { PreferenceStorage } from "./model/platform.ts";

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

export function loadWorkbench(registry: EditorRegistry, defaultEditor: EditorInput, storage: Pick<PreferenceStorage, "getItem">) {
    let saved: unknown;
    try {
        saved = JSON.parse(storage.getItem(workbenchStorageKey) ?? "null");
    } catch {
        // Unavailable storage and malformed JSON both use the default workspace.
    }
    return restoreWorkbench(saved, registry, defaultEditor);
}

// Coalesce bursts of editor changes. Serialize the latest workspace only when
// the timer fires, and keep the last successful write for equality checks.
export function workspacePersistence(
    registry: EditorRegistry,
    storage: Pick<PreferenceStorage, "getItem" | "setItem">,
    delay = 250
) {
    let pending: EditorWorkspace | undefined;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let last: string | null = null;
    try {
        last = storage.getItem(workbenchStorageKey);
    } catch {
        // Storage can be unavailable.
    }

    function flush(workspace?: EditorWorkspace) {
        clearTimeout(timer);
        timer = undefined;
        const latest = workspace ?? pending;
        pending = undefined;
        if (!latest) return;
        try {
            const value = JSON.stringify({ version: workspaceVersion, editor: serializeEditorWorkspace(latest, registry) });
            if (value === last) return;
            storage.setItem(workbenchStorageKey, value);
            last = value;
        } catch {
            // Keep the session usable and allow a subsequent flush to retry.
        }
    }

    return {
        schedule(workspace: EditorWorkspace) {
            pending = workspace;
            clearTimeout(timer);
            timer = setTimeout(() => flush(), delay);
        },
        flush,
        dispose() {
            flush();
        },
    };
}
