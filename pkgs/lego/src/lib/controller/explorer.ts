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
    onSelect = (item: OutlineEntry) => this.bench.explorer.selectOutline(item);
}
export class FolderTreeController extends Controller {
    onRightClick = (path: string) => this.bench.events.emit('rightClick', path);
    onContextMenuClick = (item: Command, path: string, file?: Document) =>
        this.bench.explorer.runContextAction(item, path, file);
    onExpandKeys = (paths: string[]) => this.bench.explorer.setExpandKeys(paths);
    onLoadData = (path: string) => this.bench.events.emit('loadData', path);
    onSelectFile = (file: Document) => this.bench.explorer.select(file);
    onDrop = (from: string, folder: string, isFolder: boolean) => this.bench.explorer.move(from, folder, isFolder);
    onUpdateFileName = (path: string, to: string, folder = this.bench.directories.includes(path)) =>
        this.bench.change('rename', path, folder, to);
    rename = (path: string, folder: boolean) => this.bench.explorer.rename(path, folder);
    remove = (path: string, folder: boolean) => this.bench.explorer.remove(path, folder);
    download = (file: Document) => this.bench.explorer.download(file);
}
