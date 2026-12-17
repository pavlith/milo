import { Controller } from './base';
import type { Document } from '../workspace/documents';
import type { Group } from '../editor/group.svelte';
import type { Command } from '../extensions/contributions.svelte';
import type { PaneSize } from '../workbench/layout.svelte';
export class EditorController extends Controller {
    onSelectTab = (file: Document, group = this.bench.current) => this.bench.open(file, group);
    onCloseTab = (file: Document, group = this.bench.current) => this.bench.requestClose(file, group);
    onCloseAll = (group = this.bench.current) => this.bench.molecule.editor.closeAll(group);
    onCloseSaved = (group = this.bench.current) => this.bench.molecule.editor.closeSaved(group);
    onCloseOther = (file: Document, group = this.bench.current) =>
        this.bench.molecule.editor.closeOther(file, group);
    onCloseToLeft = (file: Document, group = this.bench.current) =>
        this.bench.molecule.editor.closeToLeft(file, group);
    onCloseToRight = (file: Document, group = this.bench.current) =>
        this.bench.molecule.editor.closeToRight(file, group);
    onMoveTab = (file: Document, source: Group | undefined, destination: Group, index: number) =>
        this.bench.moveTab(file, source, destination, index);
    onPaneSizeChange = (sizes: PaneSize[]) => this.bench.layout.setGroupSplitSize(sizes);
    getViewState = (group = this.bench.current) =>
        this.bench.editors?.instances.get(group)?.saveViewState();
    onClickActions = (item: Command, group = this.bench.current, file?: Document) => {
        if (file) this.bench.open(file, group);
        else this.bench.current = group;
        this.bench.events.emit('editorAction', item.id, group);
        return this.bench.commands.run(item, file ?? group.active, group);
    };
    onClickContextMenu = this.onClickActions;
}
export class EditorTreeController extends Controller {
    onSelect = (file: Document, group: Group) => this.bench.open(file, group);
    onClose = (file: Document, group: Group) => this.bench.requestClose(file, group);
    onSaveGroup = (group?: Group) => this.bench.saveAll(group);
    onCloseGroup = (group: Group) => this.bench.molecule.editor.closeAll(group);
    onContextMenu = (item: Command, file: Document, group: Group) =>
        this.bench.commands.run(item, file, group);
}
