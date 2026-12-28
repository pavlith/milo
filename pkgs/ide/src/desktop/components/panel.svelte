<script lang="ts" generics="T extends PanelTab">
    import type { Snippet } from 'svelte';
    import ContributionContent from '@pavlith/ide/presentation/contribution-content.svelte';
    import { horizontalScroll } from '@pavlith/ide/presentation/horizontal-scroll';
    import { Button } from '@milo-platform/ui/button';
    import { Toolbar } from '@milo-platform/ui/toolbar';
    import ShellAction from '../../shared/components/shell-action.svelte';
    import {
        DropdownMenu,
        DropdownMenuContent,
        DropdownMenuItem,
        DropdownMenuTrigger,
    } from '@milo-platform/ui/dropdown-menu';
    import * as Tabs from '@milo-platform/ui/tabs';
    import { useWorkbenchPresentation } from '@pavlith/ide/presentation/context';
    const { translate: t } = useWorkbenchPresentation();
    import { useActions } from '@pavlith/ide/runtime/actions/context';
    import { actionIDs, paneAction } from '@pavlith/ide/runtime/actions/ids';
    import { ChevronDown, Maximize2, Minimize2, X } from '@lucide/svelte';
    import { selectedPanel } from './layout-visibility';
    import { surfaceKey, type Panel, type PanelTab } from '../../runtime/contributions.ts';
    import PanelBody from './panel-body.svelte';
    import SidebarActions from './sidebar-actions.svelte';
    import ViewRefreshButton from '../../shared/components/view-refresh-button.svelte';

    let {
        panels,
        selected,
        select,
        open,
        maximized,
        renderContent,
        extraActions,
        maximize,
        close,
    }: {
        panels: readonly T[];
        selected?: { id: string; owner?: string };
        select: (id: string) => void;
        open: boolean;
        maximized: boolean;
        renderContent?: Snippet<[T, boolean, HTMLDivElement | undefined]>;
        extraActions?: Snippet;
        maximize?: () => void;
        close?: () => void;
    } = $props();

    function hasProvider(entry: PanelTab): entry is Panel {
        return 'component' in entry || 'load' in entry;
    }
    const actions = useActions();
    const instanceId = $props.id();
    // Reordering a mounted iframe reloads its document. Only reorder the tab strip.
    const bodies = $derived(panels.toSorted((a, b) => a.id.localeCompare(b.id)));
    const current = $derived(selectedPanel(panels, selected));
    let tabs = $state<HTMLDivElement>();
    let railWidth = $state(0);
    let tabsWidth = $state(0);
    let overflow = $derived(tabsWidth > railWidth);
    let maximizeLabel = $derived($t(maximized ? 'workbench.panel.restore' : 'workbench.panel.maximize'));
    let closeLabel = $derived($t('workbench.panel.close'));

    $effect(() => {
        if (!open || !current?.id) return;
        if (railWidth && tabsWidth > railWidth) {
            tabs?.querySelector('[role="tab"][aria-selected="true"]')?.scrollIntoView({
                block: 'nearest',
                inline: 'nearest',
            });
        }
    });
</script>

<Tabs.Root
    value={current?.id ?? ''}
    onValueChange={select}
    class="@container/output-panel h-full min-h-0 min-w-0 gap-0 overflow-hidden"
    aria-label={$t('workbench.panel')}
>
    <Toolbar variant="chrome" class="bg-sidebar shrink-0 border-b px-1">
        <div class="flex min-w-0 flex-1 items-center" bind:clientWidth={railWidth}>
            <div
                bind:this={tabs}
                use:horizontalScroll
                class="min-w-0 flex-1 scrollbar-thin overflow-x-auto"
            >
                <div class="w-max" bind:clientWidth={tabsWidth}>
                    <Tabs.List variant="line" class="h-7" aria-label={$t('workbench.panel')}>
                        {#each panels as entry (surfaceKey(entry))}
                            <Tabs.Trigger
                                id={instanceId + entry.id}
                                aria-controls={instanceId + entry.id + '-content'}
                                value={entry.id}
                                class="h-6 max-w-48 shrink-0"
                                title={$t(entry.title)}
                            >
                                {#if entry.icon}<entry.icon
                                        class="size-toolbar-icon hidden @lg/output-panel:inline"
                                    />{/if}
                                <span class="truncate">{$t(entry.title)}</span>
                            </Tabs.Trigger>
                        {/each}
                    </Tabs.List>
                </div>
            </div>
            {#if overflow}
                <DropdownMenu>
                    <DropdownMenuTrigger>
                        {#snippet child({ props })}
                            <Button
                                {...props}
                                size="icon-xs"
                                variant="ghost"
                                aria-label={$t('workbench.panel.more')}
                            >
                                <ChevronDown />
                            </Button>
                        {/snippet}
                    </DropdownMenuTrigger>
                    <DropdownMenuContent
                        align="end"
                        class="max-h-64 max-w-[min(18rem,calc(100vw-1rem))] overflow-auto"
                    >
                        {#each panels as entry (surfaceKey(entry))}
                            <DropdownMenuItem onSelect={() => select(entry.id)}>
                                {#if entry.icon}<entry.icon />{/if}
                                <span class="truncate">{$t(entry.title)}</span>
                            </DropdownMenuItem>
                        {/each}
                    </DropdownMenuContent>
                </DropdownMenu>
            {/if}
        </div>
        {#if open && current?.refresh}
            <ViewRefreshButton refresh={current.refresh} title={current.title} />
        {/if}
        {#if open && current?.owner && current.actions?.length}
            <SidebarActions title={$t(current.title)} items={[{ owner: current.owner, actions: current.actions }]} />
        {/if}
        {@render extraActions?.()}
        <ShellAction
            label={maximizeLabel}
            aria-pressed={maximized}
            onclick={() =>
                maximize ? maximize() : void actions.invoke({ id: actionIDs.maximizePanel })}
        >
            {#if maximized}<Minimize2 />{:else}<Maximize2 />{/if}
        </ShellAction>
        <ShellAction
            label={closeLabel}
            onclick={() => (close ? close() : void actions.invoke({ id: paneAction('panel') }))}
        >
            <X />
        </ShellAction>
    </Toolbar>
    {#each bodies as entry (surfaceKey(entry))}
        {@const visible = open && current?.id === entry.id}
        <div
            role="tabpanel"
            id={instanceId + entry.id + '-content'}
            aria-labelledby={instanceId + entry.id}
            hidden={!visible}
            class={['min-h-0 min-w-0 overflow-hidden', !visible && 'hidden']}
            inert={!visible}
        >
            <PanelBody {entry} {visible}>
                {#snippet children(toolbar)}
                    {#if renderContent}
                        {@render renderContent(entry, visible, toolbar)}
                    {:else if hasProvider(entry)}
                        <ContributionContent {entry} props={{ visible, toolbar }} />
                    {/if}
                {/snippet}
            </PanelBody>
        </div>
    {/each}
</Tabs.Root>
