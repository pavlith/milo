<script lang="ts">
    import { ChevronRight } from '@lucide/svelte';
    import FileIcon from '../icons/FileIcon.svelte';
    import * as Context from '../components/ui/context-menu';
    import type { WorkbenchState } from '../workbench/state.svelte';
    import type { Document } from '../workspace/documents';
    let { bench }: { bench: WorkbenchState } = $props();
    const t = (key: string) => bench.prefs.t(key);
    const explorer = $derived(bench.explorer);
    async function drop(event: DragEvent, folder: string) {
        event.preventDefault();
        event.stopPropagation();
        if (event.dataTransfer?.getData('application/x-molecule-settings')) return;
        const dir = event.dataTransfer?.getData('application/x-molecule-folder');
        const from = dir || event.dataTransfer?.getData('application/x-molecule-file');
        if (!from) return;
        await bench.controllers.folderTree.onDrop(from, folder, !!dir);
    }
    const controller = $derived(bench.controllers.folderTree);
</script>

{#snippet actions(path: string, file?: Document)}
    <Context.Content>
        {#each file ? explorer.fileMenu : explorer.folderMenu as item}
            <Context.Item
                disabled={item.disabled}
                onSelect={() => {
                    void controller.onContextMenuClick(item, path, file);
                }}
            >
                {item.title}
            </Context.Item>
        {/each}
        {#if file}
            <Context.Item onSelect={() => bench.split(file)}>
                {t('contextmenu.openToTheSide')}
            </Context.Item>
            <Context.Item onSelect={() => controller.download(file)}>
                {t('contextmenu.download')}
            </Context.Item>
        {:else}
            <Context.Item onSelect={() => explorer.create(false, path + '/')}>
                {t('menu.newFile')}
            </Context.Item>
            <Context.Item onSelect={() => explorer.create(true, path + '/')}>
                {t('menu.newFolder')}
            </Context.Item>
        {/if}
        <Context.Item onSelect={() => controller.rename(path, !file)}>
            {t('contextmenu.rename')}
        </Context.Item>
        <Context.Item onSelect={() => controller.remove(path, !file)}>
            {t('contextmenu.delete')}
        </Context.Item>
    </Context.Content>
{/snippet}
{#snippet tree(prefix: string)}
    {#each explorer.children.folders.get(prefix) ?? [] as dir (dir)}
        <details
            open={!explorer.collapsed.has(dir)}
            ontoggle={(event) => explorer.setFolder(dir, event.currentTarget.open)}
        >
            <summary
                draggable="true"
                ondragover={(event) => event.preventDefault()}
                ondragstart={(event) =>
                    event.dataTransfer?.setData('application/x-molecule-folder', dir)}
                ondrop={(event) => drop(event, dir)}
            >
                <Context.Root>
                    <Context.Trigger
                        oncontextmenu={() => controller.onRightClick(dir)}
                        class="flex items-center gap-2 py-1 pl-2"
                    >
                        <ChevronRight class="arrow" size={14} /><FileIcon
                            {bench}
                            path={dir}
                            kind={explorer.collapsed.has(dir) ? 'folder' : 'folderExpanded'}
                        />{dir.slice(prefix.length)}
                    </Context.Trigger>
                    {@render actions(dir)}
                </Context.Root>
            </summary>
            {#if !explorer.collapsed.has(dir)}
                <div class="ml-3 border-l border-border">{@render tree(dir + '/')}</div>
            {/if}
        </details>
    {/each}
    {#each explorer.children.files.get(prefix) ?? [] as file (file)}
        <Context.Root>
            <Context.Trigger oncontextmenu={() => controller.onRightClick(file.path)} class="block">
                <button
                    class="row pl-7"
                    class:current={file === bench.active}
                    onclick={() => controller.onSelectFile(file)}
                    draggable="true"
                    ondragstart={(event) =>
                        event.dataTransfer?.setData('application/x-molecule-file', file.path)}
                >
                    <FileIcon {bench} path={file.path} language={file.language} />{file.path.slice(
                        prefix.length
                    )}{bench.dirty(file) ? ' •' : ''}
                </button>
            </Context.Trigger>
            {@render actions(file.path, file)}
        </Context.Root>
    {/each}
{/snippet}
<div
    role="group"
    aria-label={bench.workspace.name}
    ondragover={(event) => event.preventDefault()}
    ondrop={(event) => drop(event, '')}
>
    {#if explorer.entry && !bench.files.length && !bench.folders.length}<explorer.entry
            {bench}
        />{:else}{@render tree('')}{/if}
</div>

<style>
    summary {
        cursor: pointer;
    }
    summary {
        list-style: none;
    }
    .row {
        display: flex;
        align-items: center;
        gap: 7px;
        min-width: 100%;
        width: max-content;
        height: 28px;
        padding-right: 10px;
    }
    details[open] > summary :global(.arrow) {
        transform: rotate(90deg);
    }
    .row:hover,
    summary:hover {
        background: var(--color-muted);
    }
    .current {
        background: var(--color-accent);
        color: var(--color-accent-foreground);
    }
</style>
