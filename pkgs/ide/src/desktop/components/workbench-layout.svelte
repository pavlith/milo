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
        retainedActivities,
        visitedActivities,
        retainedSecondaryViews,
        sidebarViewMenuSelector,
        type SidebarLocation,
    } from './sidebar-views.ts';
    import { tick, untrack } from 'svelte';
    import { planSurfaceEvictions, defaultSurfaceCachePolicy } from '../../runtime/shared/surface-cache.ts';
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
    // Keep visited primary containers in their original DOM position. Moving an
    // iframe to another parent would reload its sandboxed document.
    // Contribution IDs are namespaced and unique across owners.
    let visitedPrimary = $state.raw<ReadonlySet<string>>(new Set());
    const lastUsed = new Map<string, number>();
    let previousActive: string | undefined;
    // Keyed each blocks move existing nodes when the input order changes.
    // Keep mount order independent of the order of buttons in the activity bar.
    const primaryContainers = $derived(retainedActivities(visitedPrimary, activities));
    $effect(() => {
        const available = activities.filter((entry) => sidebars.primary.has(entry.id));
        const active = activity?.id;
        const eligible = available.map((entry) => ({
            id: entry.id,
            views: sidebars.primary.get(entry.id) ?? [],
            recreatable: (sidebars.primary.get(entry.id) ?? []).every(
                (view) => view.kind !== 'custom' || (view.retention === 'recreatable' && !!view.canEvict && !!view.prepareEviction)
            ),
        }));
        const keys = new Set(eligible.map(({ id }) => id));
        let timer: ReturnType<typeof setTimeout> | undefined;
        const canEvict = (entry: typeof eligible[number]) => {
            try {
                return entry.views.every((view) =>
                    view.kind !== 'custom' || !view.canEvict || view.canEvict() === true
                );
            } catch {
                return false;
            }
        };
        const lifetime = new AbortController();
        const prune = async () => {
            const now = Date.now();
            const current = untrack(() => visitedPrimary);
            const retained = visitedActivities(current, available, activity);
            const next = new Set(retained);
            for (const key of lastUsed.keys()) if (!keys.has(key)) lastUsed.delete(key);
            if (previousActive && previousActive !== active) lastUsed.set(previousActive, now);
            previousActive = active;
            if (active && keys.has(active)) lastUsed.set(active, now);
            if (current !== retained) visitedPrimary = retained;
            const cached = eligible.filter(({ id }) => next.has(id)).map((entry) => ({
                ...entry, active: entry.id === active, lastUsedAt: lastUsed.get(entry.id) ?? now,
                protected: entry.id === active || !entry.recreatable || !canEvict(entry),
            }));
            for (const id of planSurfaceEvictions(cached, now)) {
                const candidate = cached.find((entry) => entry.id === id);
                if (lifetime.signal.aborted) return;
                if (!candidate || !canEvict(candidate)) continue;
                const attempt = new AbortController();
                const signal = AbortSignal.any([lifetime.signal, attempt.signal, AbortSignal.timeout(2000)]);
                const deadline = performance.now() + 2000;
                const preparations = candidate.views.flatMap((view) =>
                    view.kind === 'custom' && view.prepareEviction ? [view.prepareEviction] : []);
                let ready = false;
                try {
                    ready = await Promise.race([
                        Promise.all(preparations.map(async (prepare) => {
                            if (signal.aborted || await prepare(signal) !== true) attempt.abort();
                        })).then(() => !signal.aborted),
                        new Promise<boolean>((resolve) => signal.addEventListener('abort', () => resolve(false), { once: true })),
                    ]);
                } catch { /* Fail closed. */ }
                if (lifetime.signal.aborted) return;
                if (!ready || signal.aborted || performance.now() >= deadline || !canEvict(candidate) ||
                    untrack(() => activity?.id === id)) {
                    attempt.abort();
                    if (import.meta.env.DEV) console.debug('Sidebar eviction failed');
                    continue;
                }
                if (import.meta.env.DEV) console.debug('Sidebar evicted');
                next.delete(id);
                lastUsed.delete(id);
                // Commit each successful eviction before awaiting another surface.
                visitedPrimary = new Set(next);
                await tick();
                if (lifetime.signal.aborted) return;
            }
            if (lifetime.signal.aborted) return;
            const deadlines = cached.filter((entry) => next.has(entry.id) && !entry.active && entry.recreatable)
                .map((entry) => entry.lastUsedAt + defaultSurfaceCachePolicy.idleTimeoutMs);
            if (deadlines.length) timer = setTimeout(prune, Math.max(30_000, Math.min(...deadlines) - now));
        };
        prune();
        return () => { lifetime.abort(); clearTimeout(timer); };
    });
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
            {#each primaryContainers as entry (entry.id)}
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
