import { SvelteMap, SvelteSet } from 'svelte/reactivity';
import type { Component } from 'svelte';
import type { WorkbenchState } from '../workbench/state.svelte';
import type { Document } from '../workspace/documents';
import type { Command } from '../extensions/contributions.svelte';
import { constants as ids } from '../commands/constants';

export interface ExplorerPanel {
    id: string;
    title: string;
    actions?: Command[];
    component: Component<{ bench: WorkbenchState }>;
}
export interface OutlineEntry {
    name: string;
    line: number;
    column?: number;
    depth?: number;
}
export class Explorer {
    fileMenu = $state.raw<Command[]>([]);
    folderMenu = $state.raw<Command[]>([]);
    entry = $state.raw<Component<{ bench: WorkbenchState }>>();
    hidden = new SvelteSet<string>();
    toggleHeaderBar(id: string) {
        if (!this.hidden.delete(id)) this.hidden.add(id);
    }
    onClick(fn: (id: string) => void) {
        return this.bench.events.on('explorerAction', fn);
    }
    onPanelToolbarClick(fn: (panel: string, id: string) => void) {
        return this.bench.events.on('panelAction', fn);
    }
    panels = new SvelteMap<string, ExplorerPanel>();
    actions = new SvelteMap<string, Command>();
    expanded = new SvelteSet<string>([ids.SAMPLE_FOLDER_PANEL_ID]);
    collapsed = new SvelteSet<string>();
    sorted = $state(true);
    private loaded = new SvelteSet<string>();
    outlineProvider = $state.raw<(file: Document) => OutlineEntry[]>();
    constructor(private bench: WorkbenchState) {}
    addPanel(input: ExplorerPanel | ExplorerPanel[]) {
        for (const panel of Array.isArray(input) ? input : [input]) {
            this.panels.set(panel.id, panel);
            this.expanded.add(panel.id);
        }
    }
    updatePanel(panel: Pick<ExplorerPanel, 'id'> & Partial<ExplorerPanel>) {
        const previous = this.panels.get(panel.id);
        if (previous) this.panels.set(panel.id, { ...previous, ...panel });
    }
    removePanel(id: string) {
        if (!this.panels.delete(id)) return;
        this.expanded.delete(id);
        this.bench.events.emit('removePanel', id);
    }
    togglePanel(id: string) {
        if (!this.expanded.delete(id)) this.expanded.add(id);
    }
    setExpandedPanels(keys: string[]) {
        this.expanded.clear();
        for (const key of keys) this.expanded.add(key);
    }
    addAction(action: Command) {
        this.actions.set(action.id, action);
    }
    getAction(id: string) {
        return this.actions.get(id);
    }
    updateAction(action: Pick<Command, 'id'> & Partial<Command>) {
        const old = this.actions.get(action.id);
        if (old) this.actions.set(action.id, { ...old, ...action });
    }
    removeAction(id: string) {
        this.actions.delete(id);
    }
    onRemovePanel(fn: (id: string) => void) {
        return this.bench.events.on('removePanel', fn);
    }
    onCollapseAllFolders(fn: () => void) {
        return this.bench.events.on('collapse', fn);
    }
    getExpandKeys() {
        return this.bench.directories.filter((dir) => !this.collapsed.has(dir));
    }
    setExpandKeys(keys: string[]) {
        const wanted = new Set(keys);
        this.collapsed.clear();
        for (const dir of this.bench.directories) if (!wanted.has(dir)) this.collapsed.add(dir);
        this.bench.events.emit('expand', this.getExpandKeys());
    }
    setFolder(path: string, open: boolean) {
        if (open && !this.loaded.has(path)) {
            this.loaded.add(path);
            this.bench.events.emit('loadData', path);
        }
        const changed = open ? this.collapsed.delete(path) : !this.collapsed.has(path);
        if (!open) this.collapsed.add(path);
        if (changed) this.bench.events.emit('expand', this.getExpandKeys());
    }
    reveal(path: string) {
        this.bench.view = 'Explorer';
        this.expanded.add(ids.SAMPLE_FOLDER_PANEL_ID);
        const parts = path.split('/');
        for (let i = 1; i <= parts.length; i++) this.collapsed.delete(parts.slice(0, i).join('/'));
    }
    getLoadedKeys() {
        return [...this.loaded];
    }
    setLoadedKeys(keys: string[]) {
        this.loaded.clear();
        for (const key of keys) this.loaded.add(key);
    }
    remap(path: string, to?: string) {
        for (const collection of [this.loaded, this.collapsed]) {
            for (const name of [...collection]) {
                if (name === path || name.startsWith(path + '/')) {
                    collection.delete(name);
                    if (to) collection.add(to + name.slice(path.length));
                }
            }
        }
    }
    collapseAll() {
        this.setExpandKeys([]);
        this.bench.events.emit('collapse');
    }
    rotate() {
        this.bench.direction = this.bench.direction === 'horizontal' ? 'vertical' : 'horizontal';
        this.bench.events.emit('layout', this.bench.direction);
    }
    async create(folder: boolean, prefix = '') {
        const path = await this.bench.dialogs.prompt(
            this.bench.prefs.t(folder ? 'menu.newFolder' : 'menu.newFile'),
            prefix
        );
        if (path && (await this.bench.change('create', path, folder))) this.reveal(path);
    }
    async move(from: string, folder: string, isFolder: boolean) {
        const to = (folder ? folder + '/' : '') + from.split('/').at(-1);
        if (from === to) return false;
        if (!(await this.bench.change('rename', from, isFolder, to))) return false;
        this.reveal(to);
        this.bench.events.emit('drop', from, to);
        return true;
    }
    async rename(path: string, folder: boolean) {
        const to = await this.bench.dialogs.prompt(this.bench.prefs.t('contextmenu.rename'), path);
        if (to && to !== path) return this.bench.change('rename', path, folder, to);
        return false;
    }
    async remove(path: string, folder: boolean) {
        if (await this.bench.dialogs.confirm(this.bench.prefs.t('contextmenu.delete') + ' ' + path + '?'))
            return this.bench.change('delete', path, folder);
        return false;
    }
    download(file: Document) {
        const link = document.createElement('a');
        link.download = file.path.split('/').at(-1)!;
        const url = URL.createObjectURL(new Blob([file.value]));
        link.href = url;
        try {
            link.click();
        } finally {
            setTimeout(() => URL.revokeObjectURL(url), 1000);
        }
    }
    runContextAction(item: Command, path: string, file?: Document) {
        this.bench.events.emit('contextMenu', item.id, path);
        return this.bench.commands.run(item, path, file);
    }
    selectOutline(item: OutlineEntry) {
        if (this.bench.active) this.bench.jump(this.bench.active, item.line, item.column);
    }
    select(file: Document) {
        this.bench.open(file);
        this.bench.events.emit('selectFile', file);
    }
    children = $derived.by(() => {
        const folders = new Map<string, string[]>();
        const files = new Map<string, Document[]>();
        function add<T>(map: Map<string, T[]>, path: string, item: T) {
            const parent = path.slice(0, path.lastIndexOf('/') + 1);
            const list = map.get(parent) ?? [];
            list.push(item);
            map.set(parent, list);
        }
        for (const dir of this.bench.directories) add(folders, dir, dir);
        for (const file of this.bench.files) add(files, file.path, file);
        if (this.sorted)
            for (const list of files.values())
                list.sort((a, b) => a.path.localeCompare(b.path, undefined, { numeric: true }));
        return { files, folders };
    });
    outline = $derived.by(() => {
        const file = this.bench.active;
        if (!file) return [];
        if (this.outlineProvider) return this.outlineProvider(file);
        const entries: OutlineEntry[] = [];
        file.value.split('\n').forEach((line, i) => {
            const match =
                file.language === 'markdown'
                    ? /^(#{1,6})\s+(.+)/.exec(line)
                    : /^(\s*)(?:(?:export|default|async|declare|abstract)\s+)*(?:class|interface|enum|type|function|const|let|def|struct|fn|func)\s+([\w$]+)/.exec(
                          line
                      );
            if (match)
                entries.push({
                    line: i + 1,
                    name: match[2],
                    column: line.indexOf(match[2]) + 1,
                    depth: match[1].length,
                });
        });
        return entries;
    });
    reset() {
        this.hidden.clear();
        this.panels.clear();
        this.actions.clear();
        this.collapsed.clear();
        this.loaded.clear();
        this.setExpandedPanels([ids.SAMPLE_FOLDER_PANEL_ID]);
        this.sorted = true;
    }
}
