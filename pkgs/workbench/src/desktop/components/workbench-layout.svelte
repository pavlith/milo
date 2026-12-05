<script lang="ts">
    import type { ComponentView, NavigationView, View } from "@milo-platform/workbench/contributions";
    import ContributionContent from "../../shared/components/contribution-content.svelte";
    import ViewRefreshButton from "../../shared/components/view-refresh-button.svelte";
    import type { Activity } from "@milo-platform/workbench/contributions";
    import LeftSidebar from "@milo-platform/workbench/components/left-sidebar.svelte";
    import EditorArea from "@milo-platform/workbench/components/editor-area/editor-area.svelte";
    import { focusActiveEditor } from "@milo-platform/workbench/components/editor-area/focus";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { NavigationItem } from "@milo-platform/ui/sidebar/navigation";
    import ShellAction from "../../shared/components/shell-action.svelte";
    import * as Sidebar from "@milo-platform/ui/sidebar";
    import { ResizableHandle, ResizablePane, ResizablePaneGroup } from "@milo-platform/ui/resizable";
    import type { EditorManager } from "@milo-platform/workbench/editors/manager";
    import type { EditorChoice, EditorWorkspace } from "@milo-platform/workbench/editors/model";
    import { paneAction } from "@milo-platform/workbench/actions/ids";
    import { useActions } from "@milo-platform/workbench/actions/context";
    import { useWorkbenchPresentation } from "@milo-platform/workbench/components/context";
    const { translate: t } = useWorkbenchPresentation();
    import { paneDefaults, type ResizableRegion } from "@milo-platform/workbench/state";
    import { layoutRegions } from "@milo-platform/workbench/actions/layout";
    import { X } from "@lucide/svelte";
    import type { Snippet } from "svelte";

    import { collapseInitially } from "./initial-pane-layout";
    import {
        activityClickOpens,
        hasActivityViews,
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
    const actionDisabled = (action: NavigationView["action"], owner: string) => {
        $actions;
        return actions.status(action, owner) !== "enabled";
    };
    let selection = $state.raw(loadContributionSelection(activityStorageKey, preferences));
    let activity = $derived(selectedActivity(activities, selection));
    let firstWithViews = $derived(activities.find(({ id, action }) => !action && hasActivityViews(views, id)));
    let navigation = $derived(
        views.filter((view): view is NavigationView => view.action !== undefined && view.activity === activity?.id)
    );
    let primaryViews = $derived(
        views.filter((view): view is ComponentView => view.region === "primary" && view.activity === activity?.id)
    );
    let secondaryViews = $derived(views.filter((view): view is ComponentView => view.region === "secondary"));
    type Pane = ReturnType<typeof ResizablePane>;
    let primary: Pane | undefined = $state();
    let secondary: Pane | undefined = $state();
    let bottom: Pane | undefined = $state();
    let panelMounted = $state(false);
    let panelReady = $state(false);
    let focusMode = $state(false);
    let panelMaximized = $state(false);
    let primaryHasContent = $derived(navigation.length > 0 || primaryViews.length > 0);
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
        const hasViews = hasActivityViews(views, selected.id);
        const open = activityClickOpens(activity?.id === selected.id, primaryOpen, hasViews);
        saveSelection(selected);
        if (hasViews) setOpen("primary", open);
    }

    export function canToggle(region: ResizableRegion) {
        if (!getPane(region)) return false;
        if (region === "primary") return !!firstWithViews;
        if (region === "secondary") return secondaryViews.length > 0;
        return panelReady;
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

{#snippet sidebarHeader(region: "primary" | "secondary", title: string)}
    <Toolbar variant="chrome" class={["h-editor-tab shrink-0 justify-between ps-3 pe-1", region === "secondary" && "border-b"]}>
        <h2 id={`${region}-title`} data-workbench-focus tabindex="-1" class="ui-focus min-w-0 truncate text-sm font-medium">{title}</h2>
        {#if region === "primary"}
            <Toolbar variant="chrome" class="shrink-0" style="--milo-toolbar-gap: 2px">
                {#each primaryViews as entry (entry.id)}
                    {#if entry.refresh}<ViewRefreshButton refresh={entry.refresh} title={entry.title} />{/if}
                {/each}
            </Toolbar>
        {:else}
            <ShellAction
                label={$t("workbench.layout.close", title)}
                onclick={() => void actions.invoke({ id: paneAction(region) })}
            >
                <X />
            </ShellAction>
        {/if}
    </Toolbar>
{/snippet}

<Sidebar.Provider data-region="body" class="h-auto flex-1 overflow-hidden">
    <LeftSidebar
        {activities}
        activeId={activity?.id}
        {primaryOpen}
        select={selectActivity}
        hasViews={(id) => hasActivityViews(views, id)}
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
            <Sidebar.Root class="w-full overflow-hidden" inert={!primaryOpen}>
                {#if activity && primaryHasContent}
                    {@render sidebarHeader("primary", $t(activity.title))}
                    <Sidebar.Content>
                        <Sidebar.Group role="navigation" aria-labelledby="primary-title" class={navigation.length ? undefined : "min-h-0 flex-1 p-0"}>
                            {#if navigation.length}<Sidebar.GroupContent>
                                <Sidebar.Menu>
                                    {#each navigation as item (item.id)}
                                        {@const isActive = item.isActive?.() ?? false}
                                        <Sidebar.MenuItem>
                                            <NavigationItem
                                                label={$t(item.title)}
                                                selected={isActive}
                                                disabled={actionDisabled(item.action, item.owner)}
                                                onclick={() => void actions.invoke(item.action, item.owner)}
                                            >
                                                {#snippet icon()}{#if item.icon}<item.icon class="size-toolbar-icon" aria-hidden="true" />{/if}{/snippet}
                                            </NavigationItem>
                                        </Sidebar.MenuItem>
                                    {/each}
                                </Sidebar.Menu>
                            </Sidebar.GroupContent>{/if}
                            {#each primaryViews as entry (entry.id)}
                                <ContributionContent {entry} props={{}} />
                            {/each}
                        </Sidebar.Group>
                    </Sidebar.Content>
                {/if}
            </Sidebar.Root>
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
                    <div class="h-full min-w-0 overflow-hidden" inert={!secondaryOpen}>
                        <aside aria-labelledby="secondary-title" class="bg-sidebar flex h-full flex-col">
                            {@render sidebarHeader("secondary", $t("workbench.secondary"))}
                            <div class="flex-1 overflow-auto">
                                {#each secondaryViews as entry (entry.id)}
                                    <section aria-label={$t(entry.title)}>
                                        <ContributionContent {entry} props={{}} />
                                    </section>
                                {/each}
                            </div>
                        </aside>
                    </div>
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
