import type { DataExplorerSession } from "@milo-platform/view/data";
import type { EditorSession } from "@milo-platform/workbench/editors/lifecycle";
export interface DataSession extends EditorSession {
    state: DataExplorerSession;
    changed: (dirty: boolean) => void;
}
export function createDataSession(_input: unknown, changed: (dirty: boolean) => void): DataSession {
    const state: DataExplorerSession = {};
    return {
        state,
        changed,
        save: () => state.submit?.() ?? false,
        discard: () => {
            state.reset?.();
            state.draft = undefined;
            state.dirty = false;
            changed(false);
            return true;
        },
        dispose: () => {
            state.submit = undefined;
            state.reset = undefined;
        },
    };
}
