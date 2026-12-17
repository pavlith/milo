<script lang="ts">
    import { FilePlus, FolderPlus, ChevronsDownUp, SaveAll, RotateCw, X } from '@lucide/svelte';
    import FileTree from './FileTree.svelte';
    import ActionBar from '../components/navigation/ActionBar.svelte';
    import { Button } from '../components/ui/button';
    import { constants as ids } from '../commands/constants';
    import type { WorkbenchState } from '../workbench/state.svelte';
    import type { Snippet } from 'svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    const explorer = $derived(bench.explorer);
    const t = (key: string) => bench.prefs.t(key);
</script>

{#snippet panel(id: string, title: string, children: Snippet)}
    {#if !explorer.hidden.has(id)}
        <details
            open={explorer.expanded.has(id)}
            ontoggle={(event) => {
                if (event.currentTarget.open) explorer.expanded.add(id);
                else explorer.expanded.delete(id);
            }}
        >
            <summary>{title}</summary>
            {#if explorer.expanded.has(id)}{@render children()}{/if}
        </details>
    {/if}
{/snippet}
<div class="flex items-center p-2">
    <h2 class="mr-auto">{t('sidebar.explore.title')}</h2>
    <Button
        size="icon-xs"
        variant="ghost"
        aria-label={t('menu.newFile')}
        onclick={() => explorer.create(false)}
    >
        <FilePlus />
    </Button>
    <Button
        size="icon-xs"
        variant="ghost"
        aria-label={t('menu.newFolder')}
        onclick={() => explorer.create(true)}
    >
        <FolderPlus />
    </Button>
    <Button
        size="icon-xs"
        variant="ghost"
        aria-label={t('sidebar.explore.collapseFolders')}
        onclick={() => explorer.collapseAll()}
    >
        <ChevronsDownUp />
    </Button>
</div>
{#if explorer.actions.size}
    <ActionBar
        {bench}
        onaction={(action) => bench.controllers.explorer.onClick(action.id)}
        items={[...explorer.actions.values()]}
        label={t('sidebar.explore.title')}
    />
{/if}
{#snippet editors()}
    <div class="flex justify-end gap-1 px-2">
        <Button
            size="icon-xs"
            variant="ghost"
            aria-label={t('sidebar.explore.toggleVertical')}
            onclick={() => explorer.rotate()}
        >
            <RotateCw />
        </Button>
        <Button
            size="icon-xs"
            variant="ghost"
            aria-label={t('sidebar.explore.saveAll')}
            disabled={!bench.workspace.save || bench.saving}
            onclick={() => bench.saveAll()}
        >
            <SaveAll />
        </Button>
    </div>
    {#each bench.groups as group, index (group)}
        {#if bench.groups.length > 1}<div class="px-3 py-1 text-xs text-[color:var(--ide-secondary)]">
                {t('sidebar.explore.openEditor.group').replace('${i}', String(index + 1))}
            </div>{/if}
        {#each group.tabs as file (file)}
            <div
                class="flex items-center pr-2 hover:bg-muted"
                class:current={group === bench.current && file === bench.active}
            >
                <button
                    class="min-w-0 flex-1 truncate py-1 pl-3 text-left"
                    onclick={() => bench.controllers.editorTree.onSelect(file, group)}
                >
                    {file.path}{bench.dirty(file) ? ' •' : ''}
                </button>
                <Button
                    size="icon-xs"
                    variant="ghost"
                    aria-label={t('editor.close') + ' ' + file.path}
                    onclick={() => bench.controllers.editorTree.onClose(file, group)}
                >
                    <X />
                </Button>
            </div>
        {/each}
    {/each}
{/snippet}
{#snippet folders()}<FileTree {bench} />{/snippet}
{#snippet outline()}
    {#each explorer.outline as item}
        <button
            class="block w-full truncate py-1 text-left hover:bg-muted"
            style:padding-left={12 + Math.min(item.depth ?? 0, 10) * 5 + 'px'}
            onclick={() => bench.controllers.outline.onSelect(item)}
        >
            {item.name}
        </button>
    {/each}
{/snippet}
{#if bench.builtin.enabled('builtInExplorerEditorPanel')}{@render panel(
        ids.EDITOR_PANEL_ID,
        t(ids.EDITOR_PANEL_ID),
        editors
    )}{/if}
{#if bench.builtin.enabled('builtInExplorerFolderPanel')}{@render panel(
        ids.SAMPLE_FOLDER_PANEL_ID,
        t(ids.SAMPLE_FOLDER_PANEL_ID),
        folders
    )}{/if}
{#if bench.builtin.enabled('builtInExplorerOutlinePanel')}{@render panel(
        ids.OUTLINE_PANEL_ID,
        t(ids.OUTLINE_PANEL_ID),
        outline
    )}{/if}
{#each explorer.panels.values() as item (item.id)}
    {#snippet content()}
        {#if item.actions?.length}<ActionBar
                {bench}
                label={item.title}
                items={item.actions}
                onaction={(action) => bench.controllers.explorer.onToolbarClick(item.id, action.id)}
            />{/if}
        <item.component {bench} />
    {/snippet}
    {@render panel(item.id, item.title, content)}
{/each}

<style>
    h2,
    summary {
        font-size: 11px;
        text-transform: uppercase;
        letter-spacing: 0.08em;
    }
    summary {
        padding: 7px 10px;
        border-top: 1px solid var(--color-border);
        cursor: pointer;
    }
    .current {
        background: var(--color-accent);
    }
</style>
