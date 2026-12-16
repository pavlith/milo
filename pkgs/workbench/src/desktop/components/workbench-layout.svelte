<script lang="ts">
    import type { Activity, View } from "../../runtime/contributions.ts";
    import SidebarPart from "./sidebar-part.svelte";
    import {
        activitySecondaryView, defaultViewState, loadViewState, moveSidebarView, saveViewState, secondaryPresentation,
        selectSecondaryView, sidebarLayout,
        sidebarViewMenuSelector, type SidebarLocation,
    } from "./sidebar-views.ts";
    import { tick } from "svelte";
    import LeftSidebar from "@milo-platform/workbench/components/left-sidebar.svelte";
    import EditorArea from "@milo-platform/workbench/components/editor-area/editor-area.svelte";
    import { focusActiveEditor } from "@milo-platform/workbench/components/editor-area/focus";
    import * as Sidebar from "@milo-platform/ui/sidebar";
    import { ResizableHandle, ResizablePane, ResizablePaneGroup } from "@milo-platform/ui/resizable";
    import type { EditorManager } from "@milo-platform/workbench/editors/manager";
    import { activeTab, type EditorChoice, type EditorWorkspace } from "@milo-platform/workbench/editors/model";
    import { useActions } from "@milo-platform/workbench/actions/context";
    import { useWorkbenchPresentation } from "@milo-platform/workbench/components/context";
    const { translate: t } = useWorkbenchPresentation();
    import { paneDefaults, type ResizableRegion } from "@milo-platform/workbench/state";
    import { layoutRegions } from "@milo-platform/workbench/actions/layout";
    import type { Snippet } from "svelte";

    import { collapseInitially } from "./initial-pane-layout";
    import {
        activityClickOpens,
        activityStorageKey,
        loadContributionSelection,
        panelPresentation,
        paneVisible,
        resetPane,
        saveContributionSelection,
        selectedActivity,
        type ContributionSelection,
    } from "./layout-visibility";

    interface Props {
        activities: readonly Activity[];
        views: readonly View[];
        manager: EditorManager;
        editor: EditorWorkspace;
        choices: readonly EditorChoice[];
        panel: Snippet<[open: boolean, maximized: boolean]>;
    }

    let { activities, views, manager, editor, choices, panel }: Props = $props();
    const actions = useActions();
    const { preferences } = useWorkbenchPresentation();
    let viewState = $state.raw(loadViewState(preferences));
    function updateViewState(next: typeof viewState) {
        viewState = next;
        saveViewState(preferences, next);
    }

    const selectedTab = $derived(activeTab(editor.groups.find(({ id }) => id === editor.focusedGroupId)));
    const sidebars = $derived.by(() => {
        $actions;
        return sidebarLayout(views, activities, viewState, actions.context(), selectedTab);
    });
    let selection = $state.raw(loadContributionSelection(activityStorageKey, preferences));
    let activity = $derived(selectedActivity(activities, selection));
    const firstWithViews = $derived(activities.find(({ id }) => sidebars.primary.has(id)));
    const primaryViews = $derived(activity ? sidebars.primary.get(activity.id) ?? [] : []);
    const secondaryViews = $derived(sidebars.secondary);
    const secondaryContent = $derived(secondaryPresentation(activities, secondaryViews, viewState));

    function locationFor(entry: Activity): SidebarLocation | undefined {
        if (entry.secondaryView) return activitySecondaryView(entry, secondaryViews) ? "secondary" : undefined;
        if (sidebars.primary.has(entry.id)) return "primary";
        if (secondaryViews.some((view) => view.activity === entry.id)) return "secondary";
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
        if (target === "primary") {
            saveSelection(activities.find(({ id }) => id === view.activity));
        }
        if (target === "secondary") revealSecondaryView(id);
        else setOpen(target, true);
        await tick();
        const region = document.getElementById(target);
        const menu = region?.querySelector<HTMLElement>(sidebarViewMenuSelector(id));
        if (menu && !menu.closest("[inert]")) menu.focus();
        else region?.querySelector<HTMLElement>("[data-workbench-focus]")?.focus();
    }
    type Pane = ReturnType<typeof ResizablePane>;
    let primary: Pane | undefined = $state();
    let secondary: Pane | undefined = $state();
    let bottom: Pane | undefined = $state();
    let panelMounted = $state(false);
    let panelReady = $state(false);
    let focusMode = $state(false);
    let panelMaximized = $state(false);
    let primaryHasContent = $derived(primaryViews.length > 0);
    let primaryOpen = $derived(paneVisible(primary, focusMode, primaryHasContent));
    let secondaryOpen = $derived(paneVisible(secondary, focusMode, secondaryViews.length > 0));
    let panelMode = $derived(panelPresentation(bottom, focusMode, panelMaximized));
    let panelOpen = $derived(panelMode !== "hidden");
    let panelFillsCenter = $derived(panelMode === "maximized");
    const groups = {
        primary: "milo.workbench.body",
        panel: "milo.workbench.workspace",
        secondary: "milo.workbench.main",
    };
    function getPane(region: ResizableRegion) {
        switch (region) {
            case "primary":
                return primary;
            case "secondary":
                return secondary;
            case "panel":
                return bottom;
        }
    }

    export function isOpen(region: ResizableRegion) {
        switch (region) {
            case "primary":
                return primaryOpen;
            case "secondary":
                return secondaryOpen;
            case "panel":
                return panelOpen;
        }
    }
    const collapseSecondary = collapseInitially(preferences, groups.secondary, () => secondary);
    const collapsePanel = collapseInitially(
        preferences,
        groups.panel,
        () => bottom,
        () => (panelReady = true)
    );
    $effect(() => {
        if (panelReady && panelOpen) panelMounted = true;
    });

    function saveSelection(selected?: ContributionSelection) {
        selection = selected && { id: selected.id, owner: selected.owner };
        saveContributionSelection(activityStorageKey, selection, preferences);
    }

    export function forgetActivity(owner: string) {
        if (selection?.owner === owner) saveSelection();
    }

    function selectActivity(selected: Activity) {
        if (selected.action) {
            void actions.invoke(selected.action, selected.owner);
            return;
        }
        if (selected.secondaryView) {
            const view = activitySecondaryView(selected, secondaryViews);
            if (!view) return;
            if (isActivitySelected(selected)) setOpen("secondary", false);
            else revealSecondaryView(view.id);
            return;
        }
        const location = locationFor(selected);
        const open = location && activityClickOpens(activity?.id === selected.id, isOpen(location));
        if (location === "secondary" && open) {
            revealActivity(selected.id);
            return;
        }
        saveSelection(selected);
        if (location) setOpen(location, !!open);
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
        if (location === "secondary") {
            const view = secondaryViews.find(view => view.activity === entry.id);
            if (view) revealSecondaryView(view.id);
        } else setOpen(location, true);
    }

    export function canToggle(region: ResizableRegion) {
        if (!getPane(region)) return false;
        if (region === "primary") return !!firstWithViews;
        if (region === "secondary") return secondaryViews.length > 0;
        return panelReady;
    }

    function revealSecondaryView(id: string) {
        if (viewState.collapsed.has(id) || viewState.secondaryTarget !== id) {
            updateViewState(selectSecondaryView(viewState, id));
        }
        setOpen("secondary", true);
    }

    export function setOpen(region: ResizableRegion, open: boolean) {
        const pane = getPane(region);
        if (!pane || !canToggle(region)) return;
        if (open) {
            if (region === "primary" && !primaryHasContent) saveSelection(firstWithViews);
            focusMode = false;
            if (!pane.isExpanded()) pane.expand();
        } else if (pane.isExpanded()) {
            const restoreFocus = region === "panel" && !!document.activeElement?.closest('[data-region="panel"]');
            if (region === "panel") panelMaximized = false;
            pane.collapse();
            if (restoreFocus) void focusActiveEditor(manager);
        }
    }

    export function toggle(region: ResizableRegion) {
        setOpen(region, !isOpen(region));
    }

    export function isFocusMode() {
        return focusMode;
    }

    export function toggleFocusMode() {
        // Keep the panes mounted and their PaneForge layouts intact, including saved sizes.
        focusMode = !focusMode;
    }

    export function isPanelMaximized() {
        return panelFillsCenter;
    }

    export function togglePanelMaximized() {
        if (panelOpen) panelMaximized = !panelMaximized;
    }

    export function reset() {
        focusMode = false;
        panelMaximized = false;
        updateViewState(defaultViewState());
        for (const region of layoutRegions) {
            const pane = getPane(region);
            if (pane) resetPane(pane, region);
        }
    }

    function syncSidebarSize(pane: Pane | undefined, divider: HTMLElement) {
        if (!pane || !primaryOpen || !secondaryOpen) return;

        const group = divider.parentElement;
        const sidebar = group?.querySelector<HTMLElement>(`[data-region="${pane.getId()}"]`);
        if (!group || !sidebar) return;

        // Start a manual resize from the rendered width when the window has capped this sidebar.
        const availableWidth = group.clientWidth - divider.offsetWidth;
        const width = sidebar.getBoundingClientRect().width;
        if (availableWidth > 0 && (pane.getSize() * availableWidth) / 100 - width > 1) {
            pane.resize((100 * width) / availableWidth);
        }
    }
</script>

{#snippet sidebarDivider(region: "primary" | "secondary", pane: Pane | undefined)}
    {@const disabled = focusMode || (region === "primary" ? !primaryHasContent : !secondaryViews.length)}
    <ResizableHandle
        class={disabled ? "hidden" : undefined}
        {disabled}
        id={`resize-${region}`}
        aria-label={$t(`workbench.resize.${region}`)}
        onmousedowncapture={(event) => {
            if (event.button === 0) syncSidebarSize(pane, event.currentTarget);
        }}
        ontouchstartcapture={(event) => syncSidebarSize(pane, event.currentTarget)}
        onkeydowncapture={(event) => {
            if (event.key === "ArrowLeft" || event.key === "ArrowRight") syncSidebarSize(pane, event.currentTarget);
        }}
    />
{/snippet}

<Sidebar.Provider data-region="body" class="h-auto flex-1 overflow-hidden">
    <LeftSidebar
        {activities}
        isSelected={isActivitySelected}
        {locationFor}
        {isOpen}
        select={selectActivity}
    />
    <ResizablePaneGroup
        id={groups.primary}
        autoSaveId={groups.primary}
        storage={preferences}
        direction="horizontal"
        class="@container min-h-0 min-w-0 flex-1"
        data-sidebars-open={primaryOpen && secondaryOpen ? "" : undefined}
        keyboardResizeBy={2}
    >
        <ResizablePane
            bind:this={primary}
            id="primary"
            data-region="primary"
            class={["workbench-sidebar", (focusMode || !primaryHasContent) && "hidden"]}
            order={1}
            defaultSize={paneDefaults.primary.size}
            minSize={paneDefaults.primary.min}
            maxSize={paneDefaults.primary.max}
            collapsible
        >
            {#if activity && primaryHasContent}
                <SidebarPart
                    container={{ id: activity.id, location: "primary", title: activity.title, owner: activity.owner, actions: activity.actions, views: primaryViews }}
                    open={primaryOpen}
                    activeTab={selectedTab}
                    state={viewState}
                    moves={sidebars.moves}
                    updateState={updateViewState}
                    {relocate}
                />
            {/if}
        </ResizablePane>
        {@render sidebarDivider("primary", primary)}
        <ResizablePane id="workspace" order={2} minSize={100 - paneDefaults.primary.max}>
            <ResizablePaneGroup
                id={groups.secondary}
                autoSaveId={groups.secondary}
                storage={preferences}
                direction="horizontal"
                keyboardResizeBy={2}
                onLayoutChange={collapseSecondary}
            >
                <ResizablePane id="center" order={1} minSize={100 - paneDefaults.secondary.max}>
                    <ResizablePaneGroup
                        id={groups.panel}
                        autoSaveId={groups.panel}
                        storage={preferences}
                        direction="vertical"
                        keyboardResizeBy={2}
                        onLayoutChange={collapsePanel}
                    >
                        <ResizablePane
                            id="editor"
                            data-region="editor"
                            class={panelFillsCenter ? "hidden" : undefined}
                            order={1}
                            minSize={100 - paneDefaults.panel.max}
                        >
                            <main class="h-full min-w-0 overflow-hidden" aria-label={$t("workbench.editor")}>
                                <EditorArea {manager} workspace={editor} {choices} />
                            </main>
                        </ResizablePane>
                        <ResizableHandle
                            class={focusMode || panelFillsCenter ? "hidden" : undefined}
                            disabled={focusMode || panelFillsCenter}
                            id="resize-panel"
                            aria-label={$t("workbench.resize.panel")}
                            ondblclick={() => bottom?.resize(paneDefaults.panel.size)}
                        />
                        <ResizablePane
                            bind:this={bottom}
                            id="panel"
                            data-region="panel"
                            class={focusMode ? "hidden" : panelFillsCenter ? "panel-maximized" : undefined}
                            order={2}
                            defaultSize={paneDefaults.panel.size}
                            minSize={paneDefaults.panel.min}
                            maxSize={paneDefaults.panel.max}
                            collapsible
                        >
                            {#if panelMounted}
                                <div class="h-full min-w-0 overflow-hidden" hidden={!panelOpen}>
                                    {@render panel(panelOpen, panelFillsCenter)}
                                </div>
                            {/if}
                        </ResizablePane>
                    </ResizablePaneGroup>
                </ResizablePane>
                {@render sidebarDivider("secondary", secondary)}
                <ResizablePane
                    bind:this={secondary}
                    id="secondary"
                    data-region="secondary"
                    class={["workbench-sidebar", (focusMode || !secondaryViews.length) && "hidden"]}
                    order={2}
                    defaultSize={paneDefaults.secondary.size}
                    minSize={paneDefaults.secondary.min}
                    maxSize={paneDefaults.secondary.max}
                    collapsible
                >
                    {#if secondaryViews.length}
                        <SidebarPart
                            container={{ id: "milo.workbench.secondary", location: "secondary", title: "workbench.secondary", views: secondaryViews }}
                            visibleViews={secondaryContent.visible}
                            switchView={revealSecondaryView}
                            open={secondaryOpen}
                            state={viewState}
                            moves={sidebars.moves}
                            updateState={updateViewState}
                            {relocate}
                        />
                    {/if}
                </ResizablePane>
            </ResizablePaneGroup>
        </ResizablePane>
    </ResizablePaneGroup>
</Sidebar.Provider>

<style>
    /* Keep PaneForge’s normal split while changing the rendered height. */
    :global(.panel-maximized) {
        flex: 1 1 0% !important;
        min-height: 0 !important;
    }
    :global([data-sidebars-open]) :global(.workbench-sidebar) {
        /* Leave 360px for the editor plus 2px for the horizontal dividers. */
        max-inline-size: max(12cqw, calc((100cqw - 362px) / 2));
    }
</style>
