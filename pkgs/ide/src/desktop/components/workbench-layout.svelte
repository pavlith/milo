<script lang="ts">
    import type { Activity, View } from '../../runtime/contributions.ts';
    import SidebarPart from './sidebar-part.svelte';
    import {
        activitySecondaryView,
        defaultViewState,
        loadViewState,
        moveSidebarView,
        saveViewState,
        secondaryPresentation,
        selectSecondaryView,
        sidebarLayout,
        retainedSecondaryViews,
        sidebarViewMenuSelector,
        type SidebarLocation,
    } from './sidebar-views.ts';
    import { tick } from 'svelte';
    import { primaryContainers } from './primary-containers.svelte';
    import LeftSidebar from '@pavlith/ide/desktop/components/left-sidebar.svelte';
    import EditorArea from '@pavlith/ide/desktop/components/editor-area/editor-area.svelte';
    import { focusActiveEditor } from '@pavlith/ide/desktop/components/editor-area/focus';
    import * as Sidebar from '@milo-platform/ui/sidebar';
    import Renderer from '../../lib/layout/renderer.svelte';
    import { LayoutRuntime } from '../../lib/layout/runtime.svelte';
    import { projectWorkbenchLayout } from '../../lib/layout/projection';
    import { createWorkbenchLayout } from '../../lib/layout/operations';
    import { LayoutPersistence, parseWorkbenchLayout } from '../../lib/layout/persistence';
    import { onDestroy } from 'svelte';
    import type { EditorManager } from '@pavlith/ide/runtime/editors/manager';
    import {
        activeTab,
        type EditorChoice,
        type EditorWorkspace,
    } from '@pavlith/ide/runtime/editors/model';
    import { useActions } from '@pavlith/ide/runtime/actions/context';
    import { useWorkbenchPresentation } from '@pavlith/ide/presentation/context';
    const { translate: t } = useWorkbenchPresentation();
    import { type ResizableRegion } from '@pavlith/ide/runtime/state';
    import type { Snippet } from 'svelte';

    import {
        activityClickOpens,
        activityStorageKey,
        loadContributionSelection,
        saveContributionSelection,
        selectedActivity,
        type ContributionSelection,
    } from './layout-visibility';

    interface Props {
        activities: readonly Activity[];
        views: readonly View[];
        manager: EditorManager;
        editor: EditorWorkspace;
        choices: readonly EditorChoice[];
        panel: Snippet<[open: boolean, maximized: boolean]>;
    }

    let { activities, views, manager, editor, choices, panel }: Props = $props();
    let container: HTMLDivElement;
    const actions = useActions();
    const { preferences } = useWorkbenchPresentation();
    let viewState = $state.raw(loadViewState(preferences));
    function updateViewState(next: typeof viewState) {
        viewState = next;
        saveViewState(preferences, next);
    }

    const selectedTab = $derived(
        activeTab(editor.groups.find(({ id }) => id === editor.focusedGroupId))
    );
    const sidebars = $derived.by(() => {
        $actions;
        return sidebarLayout(views, activities, viewState, actions.context(), selectedTab);
    });
    let selection = $state.raw(loadContributionSelection(activityStorageKey, preferences));
    let activity = $derived(selectedActivity(activities, selection));
    const firstWithViews = $derived(activities.find(({ id }) => sidebars.primary.has(id)));
    const primaryViews = $derived(activity ? (sidebars.primary.get(activity.id) ?? []) : []);
    const containers = primaryContainers(
        () => activities.filter(entry => sidebars.primary.has(entry.id)),
        () => activity
    );
    const secondaryViews = $derived(sidebars.secondary);
    // A contextual inspector may disappear while its editor is inactive.
    // Keep its existing pane hidden until the contribution is actually removed.
    const secondaryPanes = $derived(retainedSecondaryViews(views, secondaryViews));
    const secondaryContent = $derived(secondaryPresentation(activities, secondaryViews, viewState));

    function locationFor(entry: Activity): SidebarLocation | undefined {
        if (entry.secondaryView)
            return activitySecondaryView(entry, secondaryViews) ? 'secondary' : undefined;
        if (sidebars.primary.has(entry.id)) return 'primary';
        if (secondaryViews.some((view) => view.activity === entry.id)) return 'secondary';
    }

    function isActivitySelected(entry: Activity) {
        if (!entry.secondaryView) return activity?.id === entry.id;
        const view = activitySecondaryView(entry, secondaryViews);
        return !!view && secondaryOpen && secondaryContent.standalone?.id === view.id;
    }

    async function relocate(id: string) {
        const target = sidebars.moves.get(id);
        const view = views.find((item) => item.id === id);
        if (!target || !view?.activity) return;
        updateViewState(moveSidebarView(viewState, id, target));
        if (target === 'primary') {
            saveSelection(activities.find(({ id }) => id === view.activity));
        }
        if (target === 'secondary') revealSecondaryView(id);
        else setOpen(target, true);
        await tick();
        const region = container.querySelector<HTMLElement>(`[data-region="${target}"]`);
        const focusable = (selector: string) => Array.from(region?.querySelectorAll<HTMLElement>(selector) ?? [])
            .find((element) => !element.closest('[inert], [hidden]') && element.getClientRects().length > 0);
        (focusable(sidebarViewMenuSelector(id)) ?? focusable('[data-workbench-focus]'))?.focus();
    }
    const storageKey = 'milo.workbench.layout.v1';
    const initial = createWorkbenchLayout();
    // The durable logical layout replaces PaneForge-owned geometry. Other profile keys
    // (editor sessions, activity, contribution placement) remain independently owned.
    let stored;
    try {
        const value = preferences.getItem(storageKey);
        if (value !== null) {
            stored = parseWorkbenchLayout(JSON.parse(value));
            if (!stored) throw Error('Invalid stored Workbench layout');
        }
    } catch (error) {
        // Never overwrite an unreadable or incompatible saved layout.
        throw new Error('Cannot restore Workbench layout', { cause: error });
    }
    const layout = new LayoutRuntime(initial);
    if (stored) layout.restore(stored.shell);
    let panelMounted = $state(false);
    const focusMode = $derived(layout.mode !== 'normal');
    layout.panelMaximized = stored?.panelMaximized ?? false;
    const panelMaximized = $derived(layout.panelMaximized);
    let primaryHasContent = $derived(primaryViews.length > 0);
    let primaryOpen = $derived(!focusMode && primaryHasContent && layout.isVisible('primary-sidebar'));
    let secondaryOpen = $derived(
        !focusMode && secondaryViews.length > 0 && layout.isVisible('secondary-sidebar')
    );
    let panelOpen = $derived(!focusMode && layout.isVisible('bottom-panel'));
    let panelFillsCenter = $derived(panelOpen && panelMaximized);
    const instanceId = $props.id();
    const sidebarId = (location: SidebarLocation) => instanceId + '-' + location;
    const regionId = {
        primary: 'primary-sidebar',
        secondary: 'secondary-sidebar',
        panel: 'bottom-panel',
    } as const;
    function snapshot() {
        return {
            version: 1 as const,
            shell: layout.snapshot(),
            primaryView: 'primary',
            secondaryView: 'secondary',
            panelView: 'panel',
            editorDirection: 'horizontal' as const,
            panelMaximized: panelMaximized && layout.isVisible('bottom-panel'),
        };
    }
    const persistence = new LayoutPersistence(
        {
            save: (value) => preferences.setItem(storageKey, JSON.stringify(value)),
        },
        snapshot(),
        (error) => console.error('Could not save Workbench layout', error)
    );
    $effect(() => {
        persistence.request(snapshot());
    });
    onDestroy(() => {
        void persistence.flush().finally(() => persistence.dispose());
    });
    $effect(() => {
        if (panelOpen) panelMounted = true;
    });
    const tree = $derived.by(() => {
        const shell = layout.renderSnapshot();
        for (const child of shell.root.kind === 'split' ? shell.root.children : []) {
            if (child.id === 'primary-sidebar') child.hidden ||= !primaryHasContent || focusMode;
            if (child.id === 'secondary-sidebar') child.hidden ||= !secondaryViews.length || focusMode;
            if (child.kind === 'split')
                for (const region of child.children)
                    if (region.id === 'bottom-panel') region.hidden ||= focusMode;
        }
        return projectWorkbenchLayout(shell, [], 'horizontal', panelFillsCenter);
    });
    export function isOpen(region: ResizableRegion) {
        return region === 'primary' ? primaryOpen : region === 'secondary' ? secondaryOpen : panelOpen;
    }

    function saveSelection(selected?: ContributionSelection) {
        if (selection?.id === selected?.id && selection?.owner === selected?.owner) return;
        selection = selected && { id: selected.id, owner: selected.owner };
        saveContributionSelection(activityStorageKey, selection, preferences);
    }

    export function forgetActivity(owner: string) {
        if (selection?.owner === owner) saveSelection();
    }

    function selectActivity(selected: Activity) {
        if (import.meta.env.DEV && !selected.action) {
            const start = performance.now();
            void tick().then(() => requestAnimationFrame(() =>
                console.debug('Activity switch ms', performance.now() - start)
            ));
        }
        if (selected.action) {
            void actions.invoke(selected.action, selected.owner);
            return;
        }
        if (selected.secondaryView) {
            const view = activitySecondaryView(selected, secondaryViews);
            if (!view) return;
            if (isActivitySelected(selected)) setOpen('secondary', false);
            else revealSecondaryView(view.id);
            return;
        }
        const location = locationFor(selected);
        const open = location && activityClickOpens(activity?.id === selected.id, isOpen(location));
        if (location === 'secondary' && open) {
            revealActivity(selected.id);
            return;
        }
        saveSelection(selected);
        if (location && isOpen(location) !== !!open) setOpen(location, !!open);
    }

    export function revealActivity(id: string) {
        const entry = activities.find((item) => item.id === id);
        if (!entry) return;
        if (entry.secondaryView) {
            const view = activitySecondaryView(entry, secondaryViews);
            if (view) revealSecondaryView(view.id);
            return;
        }
        const location = locationFor(entry);
        if (!location) return;
        saveSelection(entry);
        if (location === 'secondary') {
            const view = secondaryViews.find((view) => view.activity === entry.id);
            if (view) revealSecondaryView(view.id);
        } else setOpen(location, true);
    }

    export function canToggle(region: ResizableRegion) {
        return region === 'primary'
            ? !!firstWithViews
            : region === 'secondary'
              ? secondaryViews.length > 0
              : true;
    }

    function revealSecondaryView(id: string) {
        if (viewState.collapsed.has(id) || viewState.secondaryTarget !== id) {
            updateViewState(selectSecondaryView(viewState, id));
        }
        setOpen('secondary', true);
    }

    export function setOpen(region: ResizableRegion, open: boolean) {
        if (!canToggle(region)) return;
        if (open === isOpen(region) && !focusMode) return;
        if (open) {
            if (region === 'primary' && !primaryHasContent) saveSelection(firstWithViews);
            layout.mode = 'normal';
            layout.expand(regionId[region]);
        } else if (container.contains(document.activeElement) &&
            document.activeElement?.closest('[data-region="' + region + '"]')) {
            void focusActiveEditor(manager);
        }
        layout.setHidden(regionId[region], !open);
    }

    export function toggle(region: ResizableRegion) {
        setOpen(region, !isOpen(region));
    }

    export function isZenMode() {
        return layout.mode === 'zen';
    }
    export function toggleZenMode() {
        layout.toggleZenMode();
    }
    export function applyPreset(preset: import('../../lib/layout/runtime.svelte').LayoutPreset) {
        layout.applyPreset(preset);
    }
    export function isFocusMode() {
        return focusMode;
    }

    export function toggleFocusMode() {
        // Keep the panes mounted and their PaneForge layouts intact, including saved sizes.
        layout.toggleFocusMode();
    }

    export function isPanelMaximized() {
        return panelFillsCenter;
    }

    export function togglePanelMaximized() {
        if (panelOpen) layout.panelMaximized = !panelMaximized;
    }

    export function reset() {
        updateViewState(defaultViewState());
        layout.reset();
    }
</script>

{#snippet renderRegion(id: string)}
    {#if id === 'primary-sidebar'}
        <div id={sidebarId('primary')} data-region="primary" class="bg-sidebar h-full min-h-0 overflow-hidden">
            {#each containers() as entry (entry.id)}
                {@const active = activity?.id === entry.id}
                <div class="h-full min-h-0 overflow-hidden" style:display={active ? undefined : 'none'} inert={!active || !primaryOpen} aria-hidden={!active || !primaryOpen}>
                    <SidebarPart
                        container={{
                            id: entry.id,
                            location: 'primary',
                            title: entry.title,
                            owner: entry.owner,
                            actions: entry.actions,
                            views: sidebars.primary.get(entry.id) ?? [],
                        }}
                        open={active && primaryOpen}
                        activeTab={selectedTab}
                        state={viewState}
                        moves={sidebars.moves}
                        updateState={updateViewState}
                        {relocate}
                    />
                </div>
            {/each}
        </div>
    {:else if id === 'secondary-sidebar'}
        <div id={sidebarId('secondary')} data-region="secondary" class="bg-sidebar h-full min-h-0 overflow-hidden">
            {#if secondaryPanes.length}
                <SidebarPart
                    container={{
                        id: 'workbench.secondary',
                        location: 'secondary',
                        title: 'workbench.secondary',
                        views: secondaryPanes,
                    }}
                    availableViews={secondaryViews}
                    visibleViews={secondaryContent.visible}
                    switchView={revealSecondaryView}
                    open={secondaryOpen}
                    state={viewState}
                    moves={sidebars.moves}
                    updateState={updateViewState}
                    {relocate}
                />
            {/if}
        </div>
    {:else if id === 'bottom-panel'}
        <div data-region="panel" class="h-full min-h-0 overflow-hidden" inert={!panelOpen}>
            {#if panelMounted}{@render panel(panelOpen, panelFillsCenter)}{/if}
        </div>
    {:else if id === 'editor'}
        <main
            data-region="editor"
            class="h-full min-w-0 overflow-hidden"
            aria-label={$t('workbench.editor')}
        >
            <EditorArea {manager} workspace={editor} {choices} />
        </main>
    {/if}
{/snippet}

<div bind:this={container} class="contents">
    <Sidebar.Provider data-region="body" class="h-auto min-h-0 flex-1 overflow-hidden">
        <div style:display={layout.mode === 'zen' ? 'none' : 'contents'}>
            <LeftSidebar
                {sidebarId}
                {activities}
                isSelected={isActivitySelected}
                {locationFor}
                {isOpen}
                select={selectActivity}
            />
        </div>
        {#if tree}
            <Renderer
                node={tree}
                {renderRegion}
                resizeLabel={$t('workbench.resize.primary')}
                registerGroup={() => () => {}}
                onSizes={(...args) => {
                    if (!focusMode && !panelFillsCenter) layout.captureSizes(...args);
                }}
                onResetSplit={(id) => layout.resetSplit(id)}
            />
        {/if}
    </Sidebar.Provider>
</div>
