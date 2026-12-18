<script lang="ts">
    import { onMount, onDestroy, untrack } from 'svelte';
    import { provideUIStyleScope } from '@milo-platform/ui/style-scope';
    import { Atom, PanelBottom, Save, Settings } from '@lucide/svelte';
    import { initializeExtensions } from '../extensions/initialize';
    import { getThemeData } from '../settings/theme-data';
    import ActivityBar from './chrome/ActivityBar.svelte';
    import StatusBar from './chrome/StatusBar.svelte';
    import { Button } from '@milo-platform/ui/button';
    import Renderer from '../layout/renderer.svelte';
    import { editorRegionId, projectWorkbenchLayout } from '../layout/projection';
    import { Editors, monacoThemePolicy } from '../editor/monaco.svelte';
    import type { Translate } from '../../runtime/model/text';
    import { writable } from 'svelte/store';
    import { provideWorkbenchPresentation } from '../../shared/components/context';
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
    const editorTheme = monacoThemePolicy.register();
    onDestroy(() => editorTheme.dispose());
    const t = (key: string) => bench.prefs.t(key);
    let container: HTMLElement;
    const renderTree = $derived(projectWorkbenchLayout(
        bench.layout.shellSnapshot(),
        bench.groups.map((group) => group.id),
        bench.direction,
        bench.panel && bench.maximized,
        bench.layout.editorWeights(),
        bench.runtime.manager.layout,
    ));

    provideWorkbench(editors.bench.api);
    const translate = writable<Translate>(key => typeof key === 'string' ? bench.prefs.t(key) : (bench.prefs.locale === 'ru' ? key.ru : undefined) ?? key.en);
    provideWorkbenchPresentation({ translate, preferences: { getItem: key => localStorage.getItem(key), setItem: (key, value) => localStorage.setItem(key, value), removeItem: key => localStorage.removeItem(key) } });
    provideUIStyleScope({ className: 'ide', style: () => bench.themes.variables, density: () => bench.prefs.density });
    untrack(() => {
        bench.editors = editors;
        bench.workspace.beforeLoad?.(bench.api);
        initializeExtensions(bench);
    });
    onMount(() => {
        let listener: { dispose(): void } | undefined;
        let cancelled = false;
        // Marker listeners are installed only once an editor actually requests Monaco.
        const stopMount = bench.events.on("mount", () => {
            if (listener) return;
            void editors.listen().then(value => { if (cancelled || listener) value.dispose(); else listener = value; });
        });
        const stopSystemTheme = bench.themes.observeSystem(window.matchMedia('(prefers-color-scheme: dark)'));
        bench.container = container;
        bench.extensions.initialized = true;
        if (document.activeElement === document.body) container.focus({ preventScroll: true });
        bench.events.emit('ready', container);
        return () => {
            stopSystemTheme();
            cancelled = true;
            stopMount();
            listener?.dispose();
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
    $effect(() => { bench.layout.scheduleSave(); });
    $effect(() => {
        const theme = bench.themes.getColorTheme();
        untrack(() => bench.events.emit('theme', theme));
    });
    $effect(() => {
        void bench.themes.loadSelected().catch(error => {
            if (!bench.lifetime.disposed && error?.name !== 'AbortError') bench.notify(String(error));
        });
    });
    $effect(() => {
        editorTheme.update(getThemeData(bench.themes.getEditorTheme()));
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
{#each Array.from(new Set(bench.groups.flatMap(group => group.tabs))) as file (file)}
    <Model {file} {editors} />
{/each}
{#snippet renderRegion(id: string)}
    {#if id === 'primary-sidebar'}
        <Sidebar {bench} />
    {:else if id === 'secondary-sidebar'}
        <Auxiliary {bench} />
    {:else if id === 'bottom-panel'}
        <Panel {bench} />
    {:else}
        {@const group = bench.groups.find((item) => item.id === id || editorRegionId(item.id) === id)}
        {#if group}<EditorGroup {editors} {group} />{/if}
    {/if}
{/snippet}
<section
    bind:this={container}
    style={bench.themes.variables}
    data-density={bench.prefs.density}
    onfocusin={() => editorTheme.activate()}
    class="ide flex h-full flex-col"
    role="application"
    tabindex="-1"
    aria-label={bench.workspace.name}
    onkeydowncapture={(event) => bench.commands.shortcut(event)}
>
    <header class:hidden={bench.layout.mode === 'zen'} class="flex h-11 shrink-0 items-center gap-2 border-b border-border px-3">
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
                <Save />{t("editor.save") }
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
        {#if bench.prefs.activity && bench.layout.mode !== 'zen'}<ActivityBar {bench} />{/if}
        {#if renderTree}
            <Renderer maximizedRegion={bench.layout.mode === 'normal' ? undefined : bench.current.id} resizeLabel={t('layout.resize')} onResetSplit={(id) => bench.runtime.manager.resetLayoutSplit(id)} node={renderTree} {renderRegion} registerGroup={bench.layout.registerGroup} onSizes={bench.layout.captureSizes} />
        {/if}
    </div>
    {#if bench.prefs.status && bench.layout.mode !== 'zen'}<StatusBar {bench} />{/if}
</section>
<DialogHost {t} dialogs={bench.dialogs} />
