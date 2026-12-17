<script lang="ts">
    import FileIcon from '../icons/FileIcon.svelte';
    import { X, Columns2 } from '@lucide/svelte';
    import { Button } from '@milo-platform/ui/button';
    import * as Context from '@milo-platform/ui/context-menu';
    import Welcome from './Welcome.svelte';
    import Editor from './Editor.svelte';
    import Breadcrumb from '../components/navigation/Breadcrumb.svelte';
    import type { Group } from './group.svelte';
    import type { Document } from '../workspace/documents';
    import type { Editors } from './monaco';
    let { editors, group }: { editors: Editors; group: Group } = $props();
    let bench = $derived(editors.bench);
    const menus = $derived(
        group.menus ?? (bench.builtin.enabled('builtInEditorInitialMenu') ? bench.defaultMenus : [])
    );
    const actions = $derived(
        group.actions ??
            (bench.builtin.enabled('builtInEditorInitialActions') ? bench.defaultActions : [])
    );
    let custom = $derived.by(() => {
        const file = group.active;
        if (file === bench.settingsFile) return undefined;
        return file && [...bench.extensions.editors.values()].find((view) => view.accepts(file));
    });
    const t = (key: string) => bench.prefs.t(key);
    const api = $derived(bench.api.editor);
    function action(item: import('../extensions/contributions.svelte').Command, file?: Document) {
        return bench.runEditorAction(item, group, file);
    }
    function drop(event: DragEvent, index: number) {
        event.preventDefault();
        const path = event.dataTransfer?.getData('application/x-molecule-file');
        const file = event.dataTransfer?.getData('application/x-molecule-settings')
            ? bench.settingsFile
            : bench.files.find((file) => file.path === path);
        if (!file) return;
        const sourceId = Number(event.dataTransfer?.getData('application/x-molecule-group'));
        bench.moveTab(
            file,
            bench.groups.find((g) => g.id === sourceId),
            group,
            index
        );
    }
</script>

<div class="flex h-full flex-col bg-[var(--workbench-editor)]">
    <div class="flex shrink-0 items-center bg-[var(--workbench-activity-bar)]">
        <div class="flex flex-1 overflow-x-auto">
            {#each group.tabs as file, i (file)}
                <Context.ContextMenu>
                    <Context.ContextMenuTrigger class="flex">
                        <div
                            class="tab"
                            class:active={file === group.active}
                            class:focused={group === bench.current}
                        >
                            <button
                                class="flex items-center gap-2 px-3"
                                draggable="true"
                                ondragstart={(event) => {
                                    event.dataTransfer?.setData(
                                        'application/x-molecule-file',
                                        file.path
                                    );
                                    event.dataTransfer?.setData(
                                        'application/x-molecule-group',
                                        String(group.id)
                                    );
                                    if (file === bench.settingsFile)
                                        event.dataTransfer?.setData(
                                            'application/x-molecule-settings',
                                            '1'
                                        );
                                }}
                                ondragover={(event) => event.preventDefault()}
                                ondrop={(event) => drop(event, i)}
                                title={file.path}
                                onclick={() => bench.open(file, group)}
                            >
                                <FileIcon {bench} path={file.path} language={file.language} />{file.path
                                    .split('/')
                                    .at(-1)}{bench.dirty(file) ? ' •' : ''}
                            </button>
                            <Button
                                size="icon-xs"
                                variant="ghost"
                                aria-label={'Close ' + file.path}
                                onclick={() => bench.requestClose(file, group)}
                            >
                                <X />
                            </Button>
                        </div>
                    </Context.ContextMenuTrigger>
                    <Context.ContextMenuContent>
                        {#each menus as item}
                            <Context.ContextMenuItem disabled={item.disabled} onSelect={() => action(item, file)}>
                                {item.title}
                            </Context.ContextMenuItem>
                        {/each}
                        <Context.ContextMenuItem onSelect={() => bench.requestClose(file, group)}>
                            {t('editor.close')}
                        </Context.ContextMenuItem>
                        <Context.ContextMenuItem onSelect={() => api.closeOther(file, group)}>
                            {t('editor.closeOthers')}
                        </Context.ContextMenuItem>
                        <Context.ContextMenuItem onSelect={() => api.closeToLeft(file, group)}>
                            {t('editor.closeToLeft')}
                        </Context.ContextMenuItem>
                        <Context.ContextMenuItem onSelect={() => api.closeToRight(file, group)}>
                            {t('editor.closeToRight')}
                        </Context.ContextMenuItem>
                        <Context.ContextMenuItem onSelect={() => api.closeSaved(group)}>
                            {t('editor.closeSaved')}
                        </Context.ContextMenuItem>
                        <Context.ContextMenuItem onSelect={() => api.closeAll(group)}>
                            {t('editor.closeAll')}
                        </Context.ContextMenuItem>
                        <Context.ContextMenuItem
                            onSelect={() => {
                                bench.current = group;
                                bench.split(file);
                            }}
                        >
                            {t('editor.actions.splitRight')}
                        </Context.ContextMenuItem>
                    </Context.ContextMenuContent>
                </Context.ContextMenu>
            {/each}
        </div>
        {#each actions as item}
            <Button size="xs" variant="ghost" disabled={item.disabled} onclick={() => action(item)}>
                {item.title}
            </Button>
        {/each}
        <Button
            size="icon"
            variant="ghost"
            disabled={!group.active}
            aria-label={t('editor.actions.splitRight')}
            onclick={() => {
                bench.current = group;
                bench.split();
            }}
        >
            <Columns2 />
        </Button>
    </div>
    {#if group.active}
        <Breadcrumb path={group.active.path} onselect={(path) => bench.explorer.reveal(path)} />
    {:else if bench.editorEntry}
        <bench.editorEntry {bench} />
    {:else}
        <Welcome {bench} />
    {/if}
    <div class="min-h-0 flex-1" class:hidden={!group.active}>
        {#if custom && group.active}
            <custom.component {bench} {group} file={group.active} />
        {:else}
            <Editor {editors} {group} />
        {/if}
    </div>
</div>

<style>
    .tab {
        display: flex;
        align-items: center;
        height: 38px;
        white-space: nowrap;
        border-right: 1px solid var(--border);
        border-top: 2px solid transparent;
        padding-right: 6px;
        color: var(--muted-foreground);
    }
    .active {
        background: var(--workbench-editor);
        color: var(--foreground);
    }
    .active.focused {
        border-top-color: #79cfff;
    }
</style>
