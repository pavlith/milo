<script lang="ts">
    import { onMount, untrack } from 'svelte';
    import { provideUIStyleScope } from '@milo-platform/ui/style-scope';
    import { Atom, PanelBottom, Save, Settings } from '@lucide/svelte';
    import { initializeExtensions } from '../extensions/initialize';
    import { provideAppearance } from '../settings/appearance.svelte';
    import AppearanceLifecycle from '../settings/AppearanceLifecycle.svelte';
    import ActivityBar from './chrome/ActivityBar.svelte';
    import StatusBar from './chrome/StatusBar.svelte';
    import { Button } from '@milo-platform/ui/button';
    import Renderer from '../layout/renderer.svelte';
    import WorkbenchHeader from '../../desktop/components/workbench-header.svelte';
    import WorkbenchShell from '../../desktop/components/workbench-shell.svelte';
    import { projectWorkbenchLayout } from '../layout/projection';
    import { Editors } from '../editor/monaco.svelte';
    import type { Translate } from '../../runtime/model/text';
    import { writable } from 'svelte/store';
    import { provideWorkbenchPresentation } from '../../shared/components/context';
    import { provideActions } from '../../runtime/actions/context';
    import { provideWorkbench } from '../core/context';
    import type { WorkbenchState } from './state.svelte';
    import EditorArea from '../../desktop/components/editor-area/editor-area.svelte';
    import EditorGroup from '../editor/EditorGroup.svelte';
    import Sidebar from './chrome/Sidebar.svelte';
    import Auxiliary from './chrome/AuxiliaryBar.svelte';
    import Commands from '../commands/Commands.svelte';
    import Panel from './panels/Panel.svelte';
    import DialogHost from './dialogs/DialogHost.svelte';
    import Model from '../editor/DocumentModel.svelte';

    let { bench }: { bench: WorkbenchState } = $props();
    const editors = new Editors(
        untrack(() => {
            if (bench.lifetime.disposed) throw Error('Workbench has been disposed');
            return bench;
        })
    );
    provideAppearance(untrack(() => bench.appearance));
    const t = (key: string) => bench.prefs.t(key);
    let container = $state<HTMLElement>(undefined!);
    const renderTree = $derived(
        projectWorkbenchLayout(
            bench.layout.renderSnapshot(),
            [],
            bench.direction,
            bench.panel && bench.maximized
        )
    );

    provideWorkbench(editors.bench.api);
    provideActions(editors.bench.runtime.actions);
    const translate = writable<Translate>((key, ...args) => bench.translate(key, ...args));
    provideWorkbenchPresentation({
        translate,
        preferences: untrack(() => bench.preferences),
        root: () => container,
    });
    provideUIStyleScope({
        className: untrack(() => 'ide workbench-scope-' + bench.runtime.manager.instanceId),
        style: () => bench.appearance.variables,
        density: () => bench.prefs.density,
    });
    untrack(() => {
        bench.editors = editors;
        bench.workspace.beforeLoad?.(bench.api);
        initializeExtensions(bench);
    });
    onMount(() => {
        let listener: { dispose(): void } | undefined;
        let cancelled = false;
        // Marker listeners are installed only once an editor actually requests Monaco.
        const stopMount = bench.events.on('mount', () => {
            if (listener) return;
            void editors.listen().then((value) => {
                if (cancelled || listener) value.dispose();
                else listener = value;
            });
        });

        bench.container = container;
        bench.extensions.initialized = true;
        if (document.activeElement === document.body) container.focus({ preventScroll: true });
        bench.events.emit('ready', container);
        return () => {
            cancelled = true;
            stopMount();
            listener?.dispose();
            bench.disposeRegistrations();
            editors.dispose();
            bench.layout.outer = bench.layout.inner = bench.layout.groups = undefined;
            bench.layout.outerElement =
                bench.layout.innerElement =
                bench.layout.groupsElement =
                    undefined;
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
        bench.layout.scheduleSave();
    });
    $effect(() => {
        const theme = bench.themes.getColorTheme();
        untrack(() => bench.events.emit('theme', theme));
    });
    $effect(() => {
        const id = bench.view;
        untrack(() => bench.events.emit('view', id));
    });
    $effect(() => {
        const id = bench.auxiliary;
        untrack(() => bench.events.emit('auxiliary', id));
    });
    $effect(() => {
        const activities = bench.activity.runtimeItems;
        if (bench.view && !activities.some(item => bench.activity.id(item) === bench.view))
            bench.view = activities[0] ? bench.activity.id(activities[0]) : null;
        if (bench.auxiliary && !bench.extensions.runtimeViews.some(view => bench.extensions.viewID(view) === bench.auxiliary))
            bench.auxiliary = null;
    });
    function beforeUnload(event: BeforeUnloadEvent) {
        if (bench.documents.some((file) => bench.dirty(file))) {
            event.preventDefault();
            event.returnValue = true;
        }
    }
</script>

<AppearanceLifecycle appearance={bench.appearance} report={(error) => bench.notify(String(error))} />
<svelte:window onbeforeunload={beforeUnload} />
{#each Array.from(new Set(bench.groups.flatMap((group) => group.tabs))) as file (file)}
    <Model {file} {editors} />
{/each}
{#snippet renderRegion(id: string)}
    {#if id === 'primary-sidebar'}
        <Sidebar {bench} />
    {:else if id === 'secondary-sidebar'}
        <Auxiliary {bench} />
    {:else if id === 'bottom-panel'}
        <Panel {bench} />
    {:else if id === 'editor'}
        <EditorArea
            manager={bench.runtime.manager}
            workspace={bench.editorState.state}
            registerGroup={bench.layout.registerGroup}
        >
            {#snippet renderGroup(id)}
                {@const group = bench.groups.find((item) => item.id === id)}
                {#if group}<EditorGroup {editors} {group} />{/if}
            {/snippet}
        </EditorArea>
    {/if}
{/snippet}
<WorkbenchShell
    bind:element={container}
    zen={bench.layout.mode === 'zen'}
    style={bench.appearance.variables}
    data-density={bench.prefs.density}
    onfocusin={() => bench.appearance.activate()}
    class="ide flex h-full flex-col"
    role="application"
    tabindex={-1}
    aria-label={bench.workspace.name}
    onkeydowncapture={(event) => bench.commands.shortcut(event)}
>
    {#snippet header()}
        <WorkbenchHeader appName={bench.workspace.name}>
            {#snippet content()}
                <Atom class="text-[color:var(--primary)]" size={21} /><strong class="hidden md:block">
                    {bench.workspace.name}
                </strong>
                <Commands {bench} />
                <span class="mx-auto truncate text-[color:var(--muted-foreground)]">
                    {bench.workspace.name}
                </span>
                {#if bench.workspace.save || bench.active === bench.settingsFile}
                    <Button
                        size="sm"
                        variant="ghost"
                        disabled={!bench.active ||
                            !bench.dirty(bench.active) ||
                            bench.saving ||
                            bench.changing}
                        onclick={() => bench.save()}
                    >
                        <Save />{t('editor.save')}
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
            {/snippet}
        </WorkbenchHeader>
    {/snippet}
    {#snippet activity()}{#if bench.prefs.activity}<ActivityBar {bench} />{/if}{/snippet}
    {#snippet children()}
        {#if renderTree}
            <Renderer
                resizeLabel={t('layout.resize')}
                onResetSplit={(id) => bench.layout.resetSplit(id)}
                node={renderTree}
                {renderRegion}
                registerGroup={bench.layout.registerGroup}
                onSizes={bench.layout.captureSizes}
            />
        {/if}
    {/snippet}
    {#snippet status()}{#if bench.prefs.status}<StatusBar {bench} />{/if}{/snippet}
</WorkbenchShell>
<DialogHost {t} dialogs={bench.dialogs} />
