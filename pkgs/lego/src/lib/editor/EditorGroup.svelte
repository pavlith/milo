<script lang="ts">
    import FileIcon from '../icons/FileIcon.svelte';
    import { X, Columns2 } from '@lucide/svelte';
    import { Button } from '../components/ui/button';
    import * as Context from '../components/ui/context-menu';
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
    const api = $derived(bench.molecule.editor);
    function action(item: import('../extensions/contributions.svelte').Command, file?: Document) {
        return bench.controllers.editor.onClickActions(item, group, file);
    }
    function drop(event: DragEvent, index: number) {
        event.preventDefault();
        const path = event.dataTransfer?.getData('application/x-molecule-file');
        const file = event.dataTransfer?.getData('application/x-molecule-settings')
            ? bench.settingsFile
            : bench.files.find((file) => file.path === path);
        if (!file) return;
        const sourceId = Number(event.dataTransfer?.getData('application/x-molecule-group'));
        bench.controllers.editor.onMoveTab(
            file,
            bench.groups.find((g) => g.id === sourceId),
            group,
            index
        );
    }
</script>

<div class="flex h-full flex-col bg-[var(--ide-editor)]">
    <div class="flex shrink-0 items-center bg-[var(--ide-bar)]">
        <div class="flex flex-1 overflow-x-auto">
            {#each group.tabs as file, i (file)}
                <Context.Root>
                    <Context.Trigger class="flex">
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
                                onclick={() => bench.controllers.editor.onSelectTab(file, group)}
                            >
                                <FileIcon {bench} path={file.path} language={file.language} />{file.path
                                    .split('/')
                                    .at(-1)}{bench.dirty(file) ? ' •' : ''}
                            </button>
                            <Button
                                size="icon-xs"
                                variant="ghost"
                                aria-label={'Close ' + file.path}
                                onclick={() => bench.controllers.editor.onCloseTab(file, group)}
                            >
                                <X />
                            </Button>
                        </div>
                    </Context.Trigger>
                    <Context.Content>
                        {#each menus as item}
                            <Context.Item disabled={item.disabled} onSelect={() => action(item, file)}>
                                {item.title}
                            </Context.Item>
                        {/each}
                        <Context.Item onSelect={() => bench.controllers.editor.onCloseTab(file, group)}>
                            {t('editor.close')}
                        </Context.Item>
                        <Context.Item onSelect={() => api.closeOther(file, group)}>
                            {t('editor.closeOthers')}
                        </Context.Item>
                        <Context.Item onSelect={() => api.closeToLeft(file, group)}>
                            {t('editor.closeToLeft')}
                        </Context.Item>
                        <Context.Item onSelect={() => api.closeToRight(file, group)}>
                            {t('editor.closeToRight')}
                        </Context.Item>
                        <Context.Item onSelect={() => api.closeSaved(group)}>
                            {t('editor.closeSaved')}
                        </Context.Item>
                        <Context.Item onSelect={() => api.closeAll(group)}>
                            {t('editor.closeAll')}
                        </Context.Item>
                        <Context.Item
                            onSelect={() => {
                                bench.current = group;
                                bench.split(file);
                            }}
                        >
                            {t('editor.actions.splitRight')}
                        </Context.Item>
                    </Context.Content>
                </Context.Root>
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
        border-right: 1px solid var(--color-border);
        border-top: 2px solid transparent;
        padding-right: 6px;
        color: var(--ide-secondary);
    }
    .active {
        background: var(--ide-editor);
        color: var(--color-foreground);
    }
    .active.focused {
        border-top-color: #79cfff;
    }
</style>
