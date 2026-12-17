<script lang="ts">
    import { onMount, untrack } from 'svelte';
    import { provideUIStyleScope } from '@milo-platform/ui/style-scope';
    import type { PaneGroup } from 'paneforge';
    import { Atom, PanelBottom, Save, Settings } from '@lucide/svelte';
    import { initializeExtensions } from '../extensions/initialize';
    import { getThemeData } from '../settings/theme-data';
    import ActivityBar from './chrome/ActivityBar.svelte';
    import StatusBar from './chrome/StatusBar.svelte';
    import { Button } from '@milo-platform/ui/button';
    import { ResizablePaneGroup, ResizablePane, ResizableHandle } from '@milo-platform/ui/resizable';
    import { Editors, monaco } from '../editor/monaco';
    import { provideWorkbench } from '../core/context';
    import type { WorkbenchState } from './state.svelte';
    import EditorGroup from '../editor/EditorGroup.svelte';
    import Sidebar from './chrome/Sidebar.svelte';
    import Auxiliary from './chrome/AuxiliaryBar.svelte';
    import Commands from '../commands/Commands.svelte';
    import Panel from './panels/Panel.svelte';
    import DialogHost from './dialogs/DialogHost.svelte';
    import Model from '../editor/DocumentModel.svelte';

    let { bench }: { bench: WorkbenchState } = $props();
    const editors = new Editors(untrack(() => {
        if (bench.lifetime.disposed) throw Error('Workbench has been disposed');
        return bench;
    }));
    const t = (key: string) => bench.prefs.t(key);
    let container: HTMLElement;
    let outer = $state.raw<PaneGroup>();
    let inner = $state.raw<PaneGroup>();
    let groups = $state.raw<PaneGroup>();

    provideWorkbench(editors.bench.api);
    provideUIStyleScope({ className: 'ide', style: () => bench.themes.variables });
    untrack(() => {
        bench.editors = editors;
        bench.workspace.beforeLoad?.(bench.api);
        initializeExtensions(bench);
    });
    $effect(() => {
        bench.layout.outer = outer;
        bench.layout.inner = inner;
        bench.layout.groups = groups;
    });
    onMount(() => {
        const listener = editors.listen();
        bench.container = container;
        bench.extensions.initialized = true;
        if (document.activeElement === document.body) container.focus({ preventScroll: true });
        bench.events.emit('ready', container);
        return () => {
            listener.dispose();
            bench.disposeRegistrations();
            editors.dispose();
            bench.layout.outer = bench.layout.inner = bench.layout.groups = undefined;
            bench.layout.outerElement = bench.layout.innerElement = bench.layout.groupsElement = undefined;
            bench.editors = undefined;
            bench.container = undefined;
        };
    });
    $effect(() => {
        const { query, replacement } = bench.search;
        untrack(() => bench.events.emit('searchChange', query, replacement));
    });
    $effect(() => {
        const { query, replacement, options } = bench.search;
        untrack(() => bench.events.emit('search', query, replacement, options));
    });
    $effect(() => {
        const settings = bench.prefs.getSettings();
        untrack(() => {
            bench.refreshSettings();
            bench.events.emit('settings', settings);
        });
    });
    $effect(() => {
        const theme = bench.themes.getColorTheme();
        untrack(() => bench.events.emit('theme', theme));
        if (theme.colors || theme.rules) {
            monaco.editor.defineTheme(theme.id, getThemeData(theme));
        }
        monaco.editor.setTheme(theme.colors || theme.rules ? theme.id : theme.uiTheme);
    });
    $effect(() => {
        const id = bench.view;
        untrack(() => bench.events.emit('view', id));
    });
    $effect(() => {
        const id = bench.auxiliary;
        untrack(() => bench.events.emit('auxiliary', id));
    });
    function beforeUnload(event: BeforeUnloadEvent) {
        if (bench.documents.some((file) => bench.dirty(file))) {
            event.preventDefault();
            event.returnValue = true;
        }
    }
</script>

<svelte:window onbeforeunload={beforeUnload} />
{#each bench.documents as file (file)}
    <Model {file} {editors} />
{/each}
{#snippet sidebar(order: number)}
    <ResizablePane defaultSize={22} minSize={12} maxSize={45} {order}><Sidebar {bench} /></ResizablePane>
{/snippet}
<section
    bind:this={container}
    style={bench.themes.variables}
    class="ide flex h-full flex-col text-[13px]"
    role="application"
    tabindex="-1"
    aria-label={bench.workspace.name}
    onkeydowncapture={(event) => bench.commands.shortcut(event)}
>
    <header class="flex h-11 shrink-0 items-center gap-2 border-b border-border px-3">
        <Atom class="text-[color:var(--primary)]" size={21} /><strong class="hidden md:block">
            {bench.workspace.name}
        </strong>
        <Commands {bench} />
        <span class="mx-auto truncate text-[color:var(--muted-foreground)]">{bench.workspace.name}</span>
        {#if bench.workspace.save || bench.active === bench.settingsFile}
            <Button
                size="sm"
                variant="ghost"
                disabled={!bench.active || !bench.dirty(bench.active) || bench.saving || bench.changing}
                onclick={() => bench.save()}
            >
                <Save />Save
            </Button>
        {/if}
        <Button
            size="icon"
            variant="ghost"
            aria-label={t('menu.showPanel')}
            aria-pressed={bench.panel}
            onclick={bench.layout.togglePanelVisibility}
        >
            <PanelBottom />
        </Button>
        <Button
            size="icon"
            variant="ghost"
            aria-label={t('menu.settings')}
            aria-pressed={!!bench.auxiliary}
            onclick={() => (bench.auxiliary = bench.auxiliary ? null : 'Settings')}
        >
            <Settings />
        </Button>
    </header>
    <div class="flex min-h-0 flex-1">
        {#if bench.prefs.activity}<ActivityBar {bench} />{/if}
        <ResizablePaneGroup direction="horizontal" bind:paneGroup={outer} bind:ref={bench.layout.outerElement}>
            {#if bench.view && bench.layout.position === 'left'}
                {@render sidebar(1)}
                <ResizableHandle class="z-10 hover:bg-ring" />
            {/if}
            <ResizablePane order={2} minSize={15}>
                <ResizablePaneGroup direction="vertical" bind:paneGroup={inner} bind:ref={bench.layout.innerElement}>
                    {#if !bench.panel || !bench.maximized}
                        <ResizablePane order={1} minSize={20}>
                            <ResizablePaneGroup direction={bench.direction} bind:paneGroup={groups} bind:ref={bench.layout.groupsElement}>
                                {#each bench.groups as group, index (group)}
                                    {#if index}<ResizableHandle class="z-10 hover:bg-ring" />{/if}
                                    <ResizablePane order={index + 1}>
                                        <EditorGroup {editors} {group} />
                                    </ResizablePane>
                                {/each}
                            </ResizablePaneGroup>
                        </ResizablePane>
                    {/if}
                    {#if bench.panel}
                        {#if !bench.maximized}<ResizableHandle class="z-10 hover:bg-ring" />{/if}
                        <ResizablePane order={2} defaultSize={bench.maximized ? 100 : 25} minSize={10}>
                            <Panel {bench} />
                        </ResizablePane>
                    {/if}
                </ResizablePaneGroup>
            </ResizablePane>
            {#if bench.view && bench.layout.position === 'right'}
                <ResizableHandle class="z-10 hover:bg-ring" />
                {@render sidebar(3)}
            {/if}
            {#if bench.auxiliary}
                <ResizableHandle class="z-10 hover:bg-ring" />
                <ResizablePane order={4} defaultSize={22} minSize={15} maxSize={40}>
                    <Auxiliary {bench} />
                </ResizablePane>
            {/if}
        </ResizablePaneGroup>
    </div>
    {#if bench.prefs.status}<StatusBar {bench} />{/if}
</section>
<DialogHost dialogs={bench.dialogs} />
