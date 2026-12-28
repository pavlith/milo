<script lang="ts">
    import GroupPane from '../../desktop/components/editor-area/editor-group.svelte';
    import FileIcon from '../icons/FileIcon.svelte';
    import { Button } from '@milo-platform/ui/button';
    import * as Context from '@milo-platform/ui/context-menu';
    import Breadcrumb from '../components/navigation/Breadcrumb.svelte';
    import Welcome from './Welcome.svelte';
    import { writeResourceDrag, readResourceDrag } from '../workbench/drag';
    import type { Group } from './group.svelte';
    import type { Editors } from './monaco.svelte';
    import type { CloseMode, EditorTab } from '../../runtime/editors/model';

    let { editors, group }: { editors: Editors; group: Group } = $props();
    const bench = $derived(editors.bench);
    const manager = $derived(bench.runtime.manager);
    const snapshot = $derived(bench.editorState.state.groups.find((item) => item.id === group.id));
    // Observe the file adapter's reactive projection, not the manager's plain snapshot getter.
    const tabs = $derived(snapshot);
    const menus = $derived(
        group.menus ?? (bench.builtin.enabled('builtInEditorInitialMenu') ? bench.defaultMenus : [])
    );
    const editorActions = $derived(
        group.actions ??
            (bench.builtin.enabled('builtInEditorInitialActions') ? bench.defaultActions : [])
    );
    const fileOf = (tab: EditorTab) =>
        tab.resource ? bench.editorState.document(tab.resource) : undefined;
    async function close(mode: CloseMode, id: string) {
        const all = [...(snapshot?.tabs ?? [])];
        const index = all.findIndex((tab) => tab.id === id);
        const targets = (
            mode === 'self'
                ? all.slice(index, index + 1)
                : mode === 'others'
                  ? all.filter((tab) => tab.id !== id)
                  : mode === 'right'
                    ? all.slice(index + 1)
                    : all
        ).filter((tab) => mode === 'self' || !tab.pinned);
        for (const tab of targets) {
            const file = fileOf(tab);
            if (!file) continue;
            const shared = manager.state.groups.some((group) =>
                group.tabs.some((other) => other.id !== tab.id && other.resource === tab.resource)
            );
            if (shared) {
                manager.setResourceDirty(tab, false);
                if (!manager.closeClean(tab.id)) break;
                bench.events.emit('close', file, group);
            } else {
                manager.focusTab(tab.id);
                if (!(await bench.requestClose(file, group))) break;
            }
        }
    }
</script>

{#if tabs}
    <GroupPane
        {manager}
        group={tabs}
        focused={bench.current === group}
        split={bench.groups.length > 1}
        index={bench.groups.indexOf(group)}
        selectTab={(tab) => {
            manager.focusTab(tab.id);
            const file = fileOf(tab);
            if (file) bench.events.emit('select', file, group);
        }}
        keepAlive={(tab) => tab.editorTypeId !== 'ide.text' && tab.dirty}
        closeTabs={close}
        dirty={(tab) => {
            const file = fileOf(tab);
            return !!file && bench.dirty(file);
        }}
        moveToGroup={(tab) => manager.moveToOtherGroup(tab.id)}
        splitGroup={(direction) => {
            bench.current = group;
            manager.split(direction);
        }}
        closeGroup={() => {
            void close('all', tabs.activeId ?? '').then(() => {
                if (!group.tabs.length) void manager.closeGroup(group.id);
            });
        }}
        dragResource={(event, tab) => {
            const file = fileOf(tab);
            if (file)
                writeResourceDrag(event, bench, {
                    path: file.path,
                    group: group.id,
                    settings: file === bench.settingsFile,
                });
        }}
        dropResource={(event, index) => {
            const resource = readResourceDrag(event, bench);
            if (!resource || resource.folder) return;
            const file = resource.settings
                ? bench.settingsFile
                : bench.files.find((file) => file.path === resource.path);
            if (file) {
                event.preventDefault();
                bench.moveTab(
                    file,
                    bench.groups.find((group) => group.id === resource.group),
                    group,
                    index
                );
            }
        }}
    >
        {#snippet renderLabel(tab)}
            {@const file = fileOf(tab)}
            {#if file}<FileIcon {bench} path={file.path} language={file.language} /><span
                    class="truncate"
                >
                    {file.path.split('/').at(-1)}
                </span>{/if}
        {/snippet}
        {#snippet tabMenu(tab)}
            {#each menus as item}<Context.ContextMenuItem
                    disabled={item.disabled}
                    onSelect={() => bench.runEditorAction(item, group, fileOf(tab))}
                >
                    {item.title}
                </Context.ContextMenuItem>{/each}
        {/snippet}
        {#snippet toolbar()}
            {#each editorActions as item}<Button
                    size="xs"
                    variant="ghost"
                    disabled={item.disabled}
                    onclick={() => bench.runEditorAction(item, group)}
                >
                    {item.title}
                </Button>{/each}
        {/snippet}
        {#snippet breadcrumbs()}
            {#if group.active}<Breadcrumb
                    label={bench.prefs.t('navigation.breadcrumbs')}
                    path={group.active.path}
                    onselect={(path) => bench.explorer.reveal(path)}
                />{/if}
        {/snippet}
        {#snippet empty()}
            {#if bench.editorEntry}<bench.editorEntry {bench} />
            {:else}<Welcome {bench} />{/if}
        {/snippet}
    </GroupPane>
{/if}
