<script lang="ts">
    import { X } from "@lucide/svelte";
    import * as Sidebar from "@milo-platform/ui/sidebar";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { useActions } from "../../runtime/actions/context.ts";
    import { paneAction } from "../../runtime/actions/ids.ts";
    import type { ComponentView, NavigationView, ViewContainer } from "../../runtime/contributions.ts";
    import { useWorkbenchPresentation } from "../../shared/components/context.ts";
    import ShellAction from "../../shared/components/shell-action.svelte";
    import ViewRefreshButton from "../../shared/components/view-refresh-button.svelte";
    import type { ViewState } from "./sidebar-views.ts";
    import ViewPane from "./view-pane.svelte";

    let { container, open, state, toggle }: {
        container: ViewContainer;
        open: boolean;
        state: ViewState;
        toggle: (id: string) => void;
    } = $props();

    const { translate: t } = useWorkbenchPresentation();
    const actions = useActions();
    const navigation = $derived(container.views.filter((view): view is NavigationView => view.kind === "navigation"));
    const panes = $derived(container.views.filter((view): view is ComponentView => view.kind === "custom"));
    const single = $derived(!navigation.length && panes.length === 1 ? panes[0] : undefined);
    const title = $derived($t(container.location === "secondary" && single ? single.title : container.title));
    const titleId = $derived(container.location + "-title");
    function actionDisabled(item: NavigationView) {
        $actions;
        return actions.status(item.action, item.owner) !== "enabled";
    }
</script>

<Sidebar.Root class="w-full overflow-hidden" inert={!open} data-view-container={container.id} role="complementary" aria-labelledby={titleId}>
    <Toolbar variant="chrome" class={["h-editor-tab shrink-0 justify-between ps-3 pe-1", container.location === "secondary" && "border-b"]}>
        <h2 id={titleId} data-workbench-focus tabindex="-1" class="ui-focus min-w-0 truncate text-sm font-medium">{title}</h2>
        {#if single?.refresh}
            <ViewRefreshButton refresh={single.refresh} title={single.title} />
        {/if}
        {#if container.location === "secondary"}
            <ShellAction label={$t("workbench.layout.close", title)} onclick={() => void actions.invoke({ id: paneAction(container.location) })}>
                <X />
            </ShellAction>
        {/if}
    </Toolbar>
    <Sidebar.Content class="scrollbar-thin">
        {#if navigation.length}
            <Sidebar.Group role="navigation" aria-labelledby={titleId}>
                <Sidebar.GroupContent>
                    <Sidebar.Menu>
                        {#each navigation as item (item.id)}
                            {@const isActive = item.isActive?.() ?? false}
                            <Sidebar.MenuItem>
                                <Sidebar.NavigationItem label={$t(item.title)} selected={isActive} disabled={actionDisabled(item)} onclick={() => void actions.invoke(item.action, item.owner)}>
                                    {#snippet icon()}{#if item.icon}<item.icon class="size-toolbar-icon" aria-hidden="true" />{/if}{/snippet}
                                </Sidebar.NavigationItem>
                            </Sidebar.MenuItem>
                        {/each}
                    </Sidebar.Menu>
                </Sidebar.GroupContent>
            </Sidebar.Group>
        {/if}
        {#each panes as view (view)}
            <ViewPane {view} hasHeader={!single} expanded={!!single || !state.collapsed.has(view.id)} {open} toggle={() => toggle(view.id)} />
        {/each}
    </Sidebar.Content>
</Sidebar.Root>
