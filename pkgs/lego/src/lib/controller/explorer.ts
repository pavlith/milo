import { Controller } from './base';
import type { OutlineEntry } from '../explorer/state.svelte';
import type { Document } from '../workspace/documents';
import type { Command } from '../extensions/contributions.svelte';
export class ExplorerController extends Controller {
    onClick = (id: string) => this.bench.events.emit('explorerAction', id);
    onToolbarClick = (panel: string, id: string) => this.bench.events.emit('panelAction', panel, id);
    onCollapseChange = (ids: string[]) => this.bench.explorer.setExpandedPanels(ids);
    onRemovePanel = (id: string) => this.bench.explorer.removePanel(id);
}
export class OutlineController extends Controller {
    onSelect = (item: OutlineEntry) => {
        if (this.bench.active) this.bench.jump(this.bench.active, item.line, item.column);
    };
}
export class FolderTreeController extends Controller {
    onRightClick = (path: string) => this.bench.events.emit('rightClick', path);
    onContextMenuClick = (item: Command, path: string, file?: Document) => {
        this.bench.events.emit('contextMenu', item.id, path);
        return this.bench.commands.run(item, path, file);
    };
    onExpandKeys = (paths: string[]) => this.bench.explorer.setExpandKeys(paths);
    onLoadData = (path: string) => this.bench.events.emit('loadData', path);
    onSelectFile = (file: Document) => this.bench.explorer.select(file);
    onDrop = async (from: string, folder: string, isFolder: boolean) => {
        const to = (folder ? folder + '/' : '') + from.split('/').at(-1);
        if (from === to) return;
        if (await this.bench.change('rename', from, isFolder, to)) {
            this.bench.explorer.reveal(to);
            this.bench.events.emit('drop', from, to);
        }
    };
    onUpdateFileName = (path: string, to: string, folder = this.bench.directories.includes(path)) =>
        this.bench.change('rename', path, folder, to);
    rename = async (path: string, folder: boolean) => {
        const to = await this.bench.dialogs.prompt(this.bench.prefs.t('contextmenu.rename'), path);
        if (to && to !== path) return this.onUpdateFileName(path, to, folder);
    };
    remove = async (path: string, folder: boolean) => {
        if (
            await this.bench.dialogs.confirm(this.bench.prefs.t('contextmenu.delete') + ' ' + path + '?')
        )
            return this.bench.change('delete', path, folder);
    };
    download = (file: Document) => {
        const link = document.createElement('a');
        link.download = file.path.split('/').at(-1)!;
        link.href = URL.createObjectURL(new Blob([file.value]));
        link.click();
        setTimeout(() => URL.revokeObjectURL(link.href), 1000);
    };
}
