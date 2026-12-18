<script lang="ts">
    import { InteractiveTree, type TreeNode } from '@milo-platform/view/tree';
    import { writeResourceDrag, readResourceDrag, hasResourceDrag } from '../workbench/drag';
    import FileIcon from '../icons/FileIcon.svelte';
    import * as Context from '@milo-platform/ui/context-menu';
    import type { WorkbenchState } from '../workbench/state.svelte';
    import type { Document } from '../workspace/documents';
    let { bench }: { bench: WorkbenchState } = $props();
    const t = (key: string) => bench.prefs.t(key);
    const explorer = $derived(bench.explorer);
    type FileNode = TreeNode<Document>;
    function nodes(prefix: string): FileNode[] {
        return [
            ...(explorer.children.folders.get(prefix) ?? []).map((dir) => ({
                id: dir,
                name: dir.slice(prefix.length),
                isLeaf: false,
                children: nodes(dir + '/'),
            })),
            ...(explorer.children.files.get(prefix) ?? []).map((file) => ({
                id: file.path,
                name: file.path.slice(prefix.length),
                isLeaf: true,
                data: file,
            })),
        ];
    }
    const data = $derived(nodes(''));
    function expanded(nodes: FileNode[]): string[] {
        return nodes.flatMap((node) =>
            node.isLeaf
                ? []
                : [
                      ...(!explorer.collapsed.has(String(node.id)) ? [String(node.id)] : []),
                      ...expanded(node.children ?? []),
                  ]
        );
    }
    const expandKeys = $derived(expanded(data));
</script>

{#snippet actions(path: string, file?: Document)}
    <Context.ContextMenuContent>
        {#each file ? explorer.fileMenu : explorer.folderMenu as item}
            <Context.ContextMenuItem
                disabled={item.disabled}
                onSelect={() => {
                    void explorer.runContextAction(item, path, file);
                }}
            >
                {item.title}
            </Context.ContextMenuItem>
        {/each}
        {#if file}
            <Context.ContextMenuItem onSelect={() => bench.split(file)}>
                {t('contextmenu.openToTheSide')}
            </Context.ContextMenuItem>
            <Context.ContextMenuItem onSelect={() => explorer.download(file)}>
                {t('contextmenu.download')}
            </Context.ContextMenuItem>
        {:else}
            <Context.ContextMenuItem onSelect={() => explorer.create(false, path + '/')}>
                {t('menu.newFile')}
            </Context.ContextMenuItem>
            <Context.ContextMenuItem onSelect={() => explorer.create(true, path + '/')}>
                {t('menu.newFolder')}
            </Context.ContextMenuItem>
        {/if}
        <Context.ContextMenuItem onSelect={() => explorer.rename(path, !file)}>
            {t('contextmenu.rename')}
        </Context.ContextMenuItem>
        <Context.ContextMenuItem onSelect={() => explorer.remove(path, !file)}>
            {t('contextmenu.delete')}
        </Context.ContextMenuItem>
    </Context.ContextMenuContent>
{/snippet}
{#if explorer.entry && !bench.files.length && !bench.folders.length}
    <explorer.entry {bench} />
{:else}
    <div
        role="group"
        ondragover={(event) => {
            if (hasResourceDrag(event)) event.preventDefault();
        }}
        ondrop={(event) => {
            const resource = readResourceDrag(event, bench);
            if (resource && !resource.settings) {
                event.preventDefault();
                void explorer.move(resource.path, '', !!resource.folder);
            }
        }}
    >
        <InteractiveTree
            {data}
            label={bench.workspace.name}
            {expandKeys}
            activeKey={bench.active?.path}
            draggable
            onExpand={(keys, item) => explorer.setFolder(String(item.id), keys.includes(item.id))}
            onSelect={(item) => {
                if (item.data) explorer.select(item.data);
                else explorer.setFolder(String(item.id), explorer.collapsed.has(String(item.id)));
            }}
            onRename={(item) => {
                void explorer.rename(String(item.id), !item.isLeaf);
            }}
            onDropRoot={(source) => {
                void explorer.move(String(source.id), '', !source.isLeaf);
            }}
            onDropTree={(source, target) => {
                const folder = target.isLeaf
                    ? String(target.id).split('/').slice(0, -1).join('/')
                    : String(target.id);
                void explorer.move(String(source.id), folder, !source.isLeaf);
            }}
        >
            {#snippet renderTitle(item)}
                <FileIcon
                    {bench}
                    path={String(item.id)}
                    language={item.data?.language}
                    kind={item.isLeaf
                        ? undefined
                        : explorer.collapsed.has(String(item.id))
                          ? 'folder'
                          : 'folderExpanded'}
                />
                {item.name}{item.data && bench.dirty(item.data) ? ' •' : ''}
            {/snippet}
            {#snippet wrapRow(item, row)}
                <Context.ContextMenu>
                    <Context.ContextMenuTrigger
                        class="block"
                        ondragstart={(event) =>
                            writeResourceDrag(event, bench, {
                                path: String(item.id),
                                folder: !item.isLeaf,
                            })}
                        ondragover={(event) => {
                            if (hasResourceDrag(event)) {
                                event.preventDefault();
                                event.stopPropagation();
                            }
                        }}
                        ondrop={(event) => {
                            const resource = readResourceDrag(event, bench);
                            if (resource && !resource.settings) {
                                event.preventDefault();
                                event.stopPropagation();
                                const folder = item.isLeaf
                                    ? String(item.id).split('/').slice(0, -1).join('/')
                                    : String(item.id);
                                void explorer.move(resource.path, folder, !!resource.folder);
                            }
                        }}
                        oncontextmenu={() => bench.events.emit('rightClick', String(item.id))}
                    >
                        {@render row()}
                    </Context.ContextMenuTrigger>
                    {@render actions(String(item.id), item.data)}
                </Context.ContextMenu>
            {/snippet}
        </InteractiveTree>
    </div>
{/if}
