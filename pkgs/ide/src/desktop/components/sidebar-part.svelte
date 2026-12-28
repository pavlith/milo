<script lang="ts">
    import { Ellipsis, X } from '@lucide/svelte';
    import * as Sidebar from '@milo-platform/ui/sidebar';
    import { Button } from '@milo-platform/ui/button';
    import {
        DropdownMenu,
        DropdownMenuTrigger,
        DropdownMenuContent,
        DropdownMenuItem,
    } from '@milo-platform/ui/dropdown-menu';
    import { useActions } from '../../runtime/actions/context.ts';
    import { paneAction } from '../../runtime/actions/ids.ts';
    import type { EditorTab } from '../../runtime/editors/model.ts';
    import type {
        ComponentView,
        NavigationView,
        ViewContainer,
        ViewDescriptor,
    } from '../../runtime/contributions.ts';
    import { useWorkbenchPresentation } from '../../shared/components/context.ts';
    import ShellAction from '../../shared/components/shell-action.svelte';
    import ViewRefreshButton from '../../shared/components/view-refresh-button.svelte';
    import {
        reorderSidebarView,
        toggleViewState,
        type SidebarLocation,
        type ViewState,
    } from './sidebar-views.ts';
    import { sidebarControls } from './sidebar-actions.ts';
    import SidebarActions from './sidebar-actions.svelte';
    import { surfaceKey } from '../../runtime/contributions.ts';
    import ViewPane from './view-pane.svelte';

    let {
        container,
        open,
        state,
        moves,
        relocate,
        updateState,
        activeTab,
        visibleViews,
        availableViews,
        switchView,
        close,
    }: {
        container: ViewContainer;
        open: boolean;
        state: ViewState;
        activeTab?: EditorTab;
        visibleViews?: readonly ViewDescriptor[];
        availableViews?: readonly ViewDescriptor[];
        switchView?: (id: string) => void;
        close?: () => void;
        moves: ReadonlyMap<string, SidebarLocation>;
        relocate: (id: string) => void;
        updateState: (state: ViewState) => void;
    } = $props();

    const { translate: t } = useWorkbenchPresentation();
    const registry = useActions();
    const shownViews = $derived(visibleViews ?? container.views);
    const navigation = $derived(
        shownViews.filter((view): view is NavigationView => view.kind === 'navigation')
    );
    const panes = $derived(
        container.views.filter((view): view is ComponentView => view.kind === 'custom')
            .toSorted((a, b) => a.id.localeCompare(b.id))
    );
    const visiblePanes = $derived(
        shownViews.filter((view): view is ComponentView => view.kind === 'custom')
    );
    const single = $derived(
        !navigation.length && visiblePanes.length === 1 ? visiblePanes[0] : undefined
    );
    const otherViews = $derived(
        switchView ? (availableViews ?? container.views).filter((view) => !shownViews.includes(view)) : []
    );
    const title = $derived(
        $t(container.location === 'secondary' && single ? single.title : container.title)
    );
    const titleId = $props.id();
    let pendingMove: string | undefined;
    function finishMove(event: Event) {
        if (!pendingMove) return;
        const id = pendingMove;
        pendingMove = undefined;
        event.preventDefault();
        relocate(id);
    }

    function inlineActions(item: NavigationView) {
        $registry;
        return sidebarControls([item], registry, $t).filter(({ placement }) => placement === 'inline');
    }

    function actionDisabled(item: NavigationView) {
        $registry;
        return registry.status(item.action, item.owner) !== 'enabled';
    }
</script>

{#snippet viewActions(view: ComponentView, before: boolean, after: boolean)}
    {@const move = moves.get(view.id)}
    {#if view.refresh}<ViewRefreshButton refresh={view.refresh} title={view.title} />{/if}
    {#if before || after || move}
        <DropdownMenu>
            <DropdownMenuTrigger>
                {#snippet child({ props })}
                    <Button
                        {...props}
                        size="icon-xs"
                        variant="ghost"
                        data-view-layout-id={view.id}
                        aria-label={$t('workbench.view.layout', $t(view.title))}
                        title={$t('workbench.view.layout', $t(view.title))}
                    >
                        <Ellipsis />
                    </Button>
                {/snippet}
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" onCloseAutoFocus={finishMove}>
                {#if before || after}
                    <DropdownMenuItem
                        disabled={!before}
                        onSelect={() => updateState(reorderSidebarView(state, shownViews, view.id, -1))}
                    >
                        {$t('workbench.view.moveUp')}
                    </DropdownMenuItem>
                    <DropdownMenuItem
                        disabled={!after}
                        onSelect={() => updateState(reorderSidebarView(state, shownViews, view.id, 1))}
                    >
                        {$t('workbench.view.moveDown')}
                    </DropdownMenuItem>
                {/if}
                {#if move}
                    <DropdownMenuItem
                        onSelect={() => {
                            pendingMove = view.id;
                        }}
                    >
                        {$t(
                            move === 'secondary'
                                ? 'workbench.view.moveSecondary'
                                : 'workbench.view.movePrimary'
                        )}
                    </DropdownMenuItem>
                {/if}
            </DropdownMenuContent>
        </DropdownMenu>
    {/if}
{/snippet}

<Sidebar.Root
    class="w-full overflow-hidden"
    inert={!open}
    data-view-container={container.id}
    role="complementary"
    aria-labelledby={titleId}
>
    <Sidebar.SidebarHeader divider="end">
        {#snippet heading()}
            <h2
                id={titleId}
                data-workbench-focus
                tabindex="-1"
                class="ui-focus min-w-0 truncate text-sm font-medium"
                {title}
            >
                {title}
            </h2>
        {/snippet}
        {#snippet actions()}
            {#if single}{@render viewActions(single, false, false)}{/if}
            <SidebarActions
                {title}
                items={[
                    ...(container.owner ? [{ owner: container.owner, actions: container.actions }] : []),
                    ...(single ? [single] : []),
                ]}
            />
            {#if otherViews.length}
                <DropdownMenu>
                    <DropdownMenuTrigger>
                        {#snippet child({ props })}
                            <Button
                                {...props}
                                size="icon-xs"
                                variant="ghost"
                                aria-label={$t('workbench.secondary')}
                                title={$t('workbench.secondary')}
                            >
                                <Ellipsis />
                            </Button>
                        {/snippet}
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end">
                        {#each otherViews as view (view.id)}
                            <DropdownMenuItem onSelect={() => switchView?.(view.id)}>
                                {$t(view.title)}
                            </DropdownMenuItem>
                        {/each}
                    </DropdownMenuContent>
                </DropdownMenu>
            {/if}
            {#if container.location === 'secondary' && !(single?.region === 'secondary' && single.hideContainerClose)}
                <ShellAction
                    label={$t('workbench.layout.close', title)}
                    onclick={() =>
                        close ? close() : void registry.invoke({ id: paneAction(container.location) })}
                >
                    <X />
                </ShellAction>
            {/if}
        {/snippet}
    </Sidebar.SidebarHeader>
    <Sidebar.Content class="scrollbar-thin">
        {#if navigation.length}
            <Sidebar.PrimarySidebar aria-labelledby={titleId}>
                <Sidebar.Menu>
                    {#each navigation as item (item.id)}
                        {@const isActive = item.isActive?.(activeTab) ?? false}
                        <Sidebar.MenuItem>
                            <Sidebar.NavigationItem
                                label={$t(item.title)}
                                selected={isActive}
                                disabled={actionDisabled(item)}
                                actionItems={inlineActions(item)}
                                contextMenu
                                onclick={() => void registry.invoke(item.action, item.owner)}
                            >
                                {#snippet icon()}{#if item.icon}<item.icon
                                            aria-hidden="true"
                                        />{/if}{/snippet}
                            </Sidebar.NavigationItem>
                        </Sidebar.MenuItem>
                    {/each}
                </Sidebar.Menu>
            </Sidebar.PrimarySidebar>
        {/if}
        {#each panes as view (surfaceKey(view))}
            {@const index = visiblePanes.indexOf(view)}
            <ViewPane
                {view}
                hasHeader={!single}
                hidden={index < 0}
                order={index}
                expanded={index >= 0 && (!!single || !state.collapsed.has(view.id))}
                {open}
                toggle={() => updateState(toggleViewState(state, view.id))}
            >
                {#snippet actions()}
                    {@render viewActions(view, index > 0, index < visiblePanes.length - 1)}
                    <SidebarActions title={$t(view.title)} items={[view]} />
                {/snippet}
            </ViewPane>
        {/each}
    </Sidebar.Content>
</Sidebar.Root>
