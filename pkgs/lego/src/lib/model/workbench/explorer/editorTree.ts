import type { IEditorGroup } from '../editor';
import type { UniqueId } from '../../../typings';
export enum EditorTreeEvent {
    onClose = 'editorTree.close',
    onSelect = 'editorTree.select',
    onCloseOthers = 'editorTree.closeOthers',
    onCloseSaved = 'editorTree.closeSaved',
    onCloseAll = 'editorTree.closeAll',
    onSaveAll = 'editorTree.saveAll',
    onSplitEditorLayout = 'editorTree.splitEditorLayout',
    onToolbarClick = 'editorTree.toolbarClick',
    onContextMenu = 'editorTree.contextMenuClick',
}

export class EditorTree {
    constructor(public groups: IEditorGroup[] = []) {}
    getGroup(id: UniqueId) {
        return this.groups.find((group) => group.id === id);
    }
    getTabs(id: UniqueId) {
        return this.getGroup(id)?.data ?? [];
    }
    get activeTabs() {
        return this.groups.flatMap((group) => (group.tab ? [group.tab] : []));
    }
}
