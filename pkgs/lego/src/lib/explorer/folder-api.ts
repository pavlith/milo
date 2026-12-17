import type { WorkbenchState } from '../workbench/state.svelte';
import type { Document } from '../workspace/documents';
export function createFolderTree(bench: WorkbenchState, resolve: (id: string) => Document | undefined) {
    const listen = bench.events.listen;
    return {
        reset() {
            bench.explorer.collapsed.clear();
            bench.explorer.setLoadedKeys([]);
            bench.explorer.fileMenu = [];
            bench.explorer.folderMenu = [];
            bench.explorer.entry = undefined;
        },
        setEntry: (component: typeof bench.explorer.entry) => (bench.explorer.entry = component),
        setFileContextMenu: (items: typeof bench.explorer.fileMenu) => (bench.explorer.fileMenu = items),
        setFolderContextMenu: (items: typeof bench.explorer.folderMenu) =>
            (bench.explorer.folderMenu = items),
        getFileContextMenu: () => bench.explorer.fileMenu,
        getFolderContextMenu: () => bench.explorer.folderMenu,
        onContextMenu: listen('contextMenu'),
        onRightClick: listen('rightClick'),
        onLoadData: listen('loadData'),
        onUpdateFileName: listen('fileName'),
        update(data: Document) {
            const file = resolve(data.path);
            if (!file) throw Error('Unknown file: ' + data.path);
            file.value = data.value;
            if (data.language) file.language = data.language;
            bench.events.emit('update', file);
        },
        getExpandKeys: () => bench.explorer.getExpandKeys(),
        setExpandKeys: (keys: string[]) => bench.explorer.setExpandKeys(keys),
        setLoadedKeys: (keys: string[]) => bench.explorer.setLoadedKeys(keys),
        getLoadedKeys: () => bench.explorer.getLoadedKeys(),
        getParentNode: (path: string) =>
            path.includes('/') ? path.slice(0, path.lastIndexOf('/')) : null,
        setActive(path: string) {
            const file = resolve(path);
            if (file) {
                bench.explorer.reveal(path);
                bench.explorer.select(file);
            }
        },
        toggleAutoSort: () => (bench.explorer.sorted = !bench.explorer.sorted),
        onDropTree: listen('drop'),
        onSelectFile: listen('selectFile'),
        onExpandKeys: listen('expand'),
        onCreate: listen('create'),
        onRemove: listen('remove'),
        onRename: listen('rename'),
        get: (path: string) => bench.files.find((file) => file.path === path),
        add: (file: Document) => bench.addDocument(file),
        remove: (path: string) => bench.change('delete', path, bench.directories.includes(path)),
        rename: (path: string, to: string) =>
            bench.change('rename', path, bench.directories.includes(path), to),
    };
}
