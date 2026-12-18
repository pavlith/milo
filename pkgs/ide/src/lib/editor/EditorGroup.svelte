<script lang="ts">
    import { writeResourceDrag, readResourceDrag } from '../workbench/drag';
    import FileIcon from '../icons/FileIcon.svelte';
    import { EditorTabs } from '@milo-platform/ui/editor-tabs';
    import { Columns2 } from '@lucide/svelte';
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
    const editorActions = $derived(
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
    const tabKeys = new WeakMap<Document, string>();
    let nextTabKey = 0;
    function tabKey(file: Document): string {
        let key = tabKeys.get(file);
        if (!key) {
            key = String(++nextTabKey);
            tabKeys.set(file, key);
        }
        return key;
    }
    function drop(event: DragEvent, index: number) {
        event.preventDefault();
        const resource = readResourceDrag(event, bench);
        if (!resource || resource.folder) return;
        const file = resource.settings
            ? bench.settingsFile
            : bench.files.find((file) => file.path === resource.path);
        if (!file) return;
        const sourceId = resource.group;
        bench.moveTab(
            file,
            bench.groups.find((g) => g.id === sourceId),
            group,
            index
        );
    }
</script>

<div
    class="h-full min-h-0 bg-[var(--workbench-editor)]"
    style="--editor-tabs-background: var(--workbench-activity-bar); --editor-tabs-active-background: var(--workbench-editor)"
>
    <EditorTabs
        items={group.tabs}
        keyOf={tabKey}
        titleOf={(file) => file.path}
        activeKey={group.active ? tabKey(group.active) : undefined}
        focused={group === bench.current}
        label={t('editor.tabs')}
        toolbarLabel={t('editor.toolbar')}
        closeLabel={(file) => t('editor.close') + ' ' + file.path}
        select={(file) => bench.open(file, group)}
        close={(file) => bench.requestClose(file, group)}
        dirty={(file) => bench.dirty(file)}
        dragStart={(event, file) =>
            writeResourceDrag(event, bench, {
                path: file.path,
                group: group.id,
                settings: file === bench.settingsFile,
            })}
        {drop}
    >
        {#snippet renderLabel(file)}
            <FileIcon {bench} path={file.path} language={file.language} />{file.path.split('/').at(-1)}
        {/snippet}
        {#snippet wrapTab(file, tab)}
            <Context.ContextMenu>
                <Context.ContextMenuTrigger class="flex">{@render tab()}</Context.ContextMenuTrigger>
                <Context.ContextMenuContent>
                    {#each menus as item}
                        <Context.ContextMenuItem
                            disabled={item.disabled}
                            onSelect={() => action(item, file)}
                        >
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
        {/snippet}
        {#snippet actions()}
            {#each editorActions as item}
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
        {/snippet}
        {#snippet children()}
            {#if group.active}
                <Breadcrumb
                    label={t('navigation.breadcrumbs')}
                    path={group.active.path}
                    onselect={(path) => bench.explorer.reveal(path)}
                />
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
        {/snippet}
    </EditorTabs>
</div>
