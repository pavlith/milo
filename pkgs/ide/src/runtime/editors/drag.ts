import type { EditorManager } from './manager.ts';

export const editorDragType = 'application/x-pavlith-ide-editor';
/** The manager instance is part of the payload; IDs alone are never authority. */
export function writeEditorDrag(event: DragEvent, manager: EditorManager, tab: string) {
    if (!manager.state.groups.some((group) => group.tabs.some((item) => item.id === tab))) return;
    event.dataTransfer?.setData(editorDragType, JSON.stringify({ instance: manager.instanceId, tab }));
    if (event.dataTransfer) event.dataTransfer.effectAllowed = 'move';
}
export function readEditorDrag(event: DragEvent, manager: EditorManager): string | undefined {
    try {
        const value = JSON.parse(event.dataTransfer?.getData(editorDragType) || 'null');
        if (
            value?.instance === manager.instanceId &&
            typeof value.tab === 'string' &&
            manager.state.groups.some((group) => group.tabs.some((tab) => tab.id === value.tab))
        )
            return value.tab;
    } catch {
        /* Untrusted or unrelated drag. */
    }
}
