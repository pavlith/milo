<script lang="ts">
    import { Ellipsis, X } from "@lucide/svelte";
    import * as Sidebar from "@milo-platform/ui/sidebar";
    import { Button } from "@milo-platform/ui/button";
    import { DropdownMenu, DropdownMenuTrigger, DropdownMenuContent, DropdownMenuItem } from "@milo-platform/ui/dropdown-menu";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { useActions } from "../../runtime/actions/context.ts";
    import { paneAction } from "../../runtime/actions/ids.ts";
    import type { EditorTab } from "../../runtime/editors/model.ts";
    import type { ComponentView, NavigationView, ViewContainer } from "../../runtime/contributions.ts";
    import { useWorkbenchPresentation } from "../../shared/components/context.ts";
    import ShellAction from "../../shared/components/shell-action.svelte";
    import ViewRefreshButton from "../../shared/components/view-refresh-button.svelte";
    import { reorderSidebarView, toggleViewState, type SidebarLocation, type ViewState } from "./sidebar-views.ts";
    import { sidebarControls } from "./sidebar-actions.ts";
    import SidebarActions from "./sidebar-actions.svelte";
    import ViewPane from "./view-pane.svelte";

    let { container, open, state, moves, relocate, updateState, activeTab }: {
        container: ViewContainer;
        open: boolean;
        state: ViewState;
        activeTab?: EditorTab;
        moves: ReadonlyMap<string, SidebarLocation>;
        relocate: (id: string) => void;
        updateState: (state: ViewState) => void;
    } = $props();

    const { translate: t } = useWorkbenchPresentation();
    const actions = useActions();
    const navigation = $derived(container.views.filter((view): view is NavigationView => view.kind === "navigation"));
    const panes = $derived(container.views.filter((view): view is ComponentView => view.kind === "custom"));
    const single = $derived(!navigation.length && panes.length === 1 ? panes[0] : undefined);
    const title = $derived($t(container.location === "secondary" && single ? single.title : container.title));
    const titleId = $derived(container.location + "-title");
    let pendingMove: string | undefined;
    function finishMove(event: Event) {
        if (!pendingMove) return;
        const id = pendingMove;
        pendingMove = undefined;
        event.preventDefault();
        relocate(id);
    }

    function inlineActions(item: NavigationView) {
        $actions;
        return sidebarControls([item], actions, $t).filter(({ placement }) => placement === "inline");
    }

    function actionDisabled(item: NavigationView) {
        $actions;
        return actions.status(item.action, item.owner) !== "enabled";
    }
</script>

{#snippet viewActions(view: ComponentView, before: boolean, after: boolean)}
    {@const move = moves.get(view.id)}
    {#if view.refresh}<ViewRefreshButton refresh={view.refresh} title={view.title} />{/if}
    {#if before || after || move}
        <DropdownMenu>
            <DropdownMenuTrigger>
                {#snippet child({ props })}
                    <Button {...props} size="icon-xs" variant="ghost" data-view-layout-id={view.id}
                        aria-label={$t("workbench.view.layout", $t(view.title))} title={$t("workbench.view.layout", $t(view.title))}>
                        <Ellipsis />
                    </Button>
                {/snippet}
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" onCloseAutoFocus={finishMove}>
                {#if before || after}
                    <DropdownMenuItem disabled={!before} onSelect={() => updateState(reorderSidebarView(state, container.views, view.id, -1))}>
                        {$t("workbench.view.moveUp")}
                    </DropdownMenuItem>
                    <DropdownMenuItem disabled={!after} onSelect={() => updateState(reorderSidebarView(state, container.views, view.id, 1))}>
                        {$t("workbench.view.moveDown")}
                    </DropdownMenuItem>
                {/if}
                {#if move}
                    <DropdownMenuItem onSelect={() => { pendingMove = view.id; }}>
                        {$t(move === "secondary" ? "workbench.view.moveSecondary" : "workbench.view.movePrimary")}
                    </DropdownMenuItem>
                {/if}
            </DropdownMenuContent>
        </DropdownMenu>
    {/if}
{/snippet}

<Sidebar.Root class="w-full overflow-hidden" inert={!open} data-view-container={container.id} role="complementary" aria-labelledby={titleId}>
    <Toolbar variant="chrome" data-sidebar-action-scope class={["h-editor-tab shrink-0 justify-between ps-3 pe-1", container.location === "secondary" && "border-b"]}>
        <h2 id={titleId} data-workbench-focus tabindex="-1" class="ui-focus min-w-0 truncate text-sm font-medium">{title}</h2>
        <div class="flex shrink-0 items-center">
            {#if single}{@render viewActions(single, false, false)}{/if}
            <SidebarActions {title} items={[
                ...(container.owner ? [{ owner: container.owner, actions: container.actions }] : []),
                ...(single ? [single] : []),
            ]} />
            {#if container.location === "secondary"}
                <ShellAction label={$t("workbench.layout.close", title)} onclick={() => void actions.invoke({ id: paneAction(container.location) })}>
                    <X />
                </ShellAction>
            {/if}
        </div>
    </Toolbar>
    <Sidebar.Content class="scrollbar-thin">
        {#if navigation.length}
            <Sidebar.Group role="navigation" aria-labelledby={titleId}>
                <Sidebar.GroupContent>
                    <Sidebar.Menu>
                        {#each navigation as item (item.id)}
                            {@const isActive = item.isActive?.(activeTab) ?? false}
                            <Sidebar.MenuItem>
                                <Sidebar.NavigationItem label={$t(item.title)} selected={isActive} disabled={actionDisabled(item)} actionItems={inlineActions(item)} onclick={() => void actions.invoke(item.action, item.owner)}>
                                    {#snippet icon()}{#if item.icon}<item.icon class="size-toolbar-icon" aria-hidden="true" />{/if}{/snippet}
                                </Sidebar.NavigationItem>
                            </Sidebar.MenuItem>
                        {/each}
                    </Sidebar.Menu>
                </Sidebar.GroupContent>
            </Sidebar.Group>
        {/if}
        {#each panes as view, index (view.id)}
            <ViewPane {view} hasHeader={!single} expanded={!!single || !state.collapsed.has(view.id)} {open}
                toggle={() => updateState(toggleViewState(state, view.id))}>
                {#snippet actions()}
                    <div class="flex shrink-0 items-center">
                        {@render viewActions(view, index > 0, index < panes.length - 1)}
                        <SidebarActions title={$t(view.title)} items={[view]} />
                    </div>
                {/snippet}
            </ViewPane>
        {/each}
    </Sidebar.Content>
</Sidebar.Root>
