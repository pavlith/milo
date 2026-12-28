<script lang="ts" generics="T extends Pick<Panel, 'id' | 'title' | 'icon' | 'toolbar'>">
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
    import type { Panel } from '@pavlith/ide/runtime/contributions';
    import { useWorkbenchPresentation } from '@pavlith/ide/presentation/context';
    const { translate: t } = useWorkbenchPresentation();
    import { useActions } from '@pavlith/ide/runtime/actions/context';
    import { actionIDs, paneAction } from '@pavlith/ide/runtime/actions/ids';
    import { ChevronDown, Maximize2, Minimize2, X } from '@lucide/svelte';
    import { SvelteMap } from 'svelte/reactivity';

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
        selected?: T;
        select: (id: string) => void;
        open: boolean;
        maximized: boolean;
        renderContent?: Snippet<[T, boolean, HTMLDivElement | undefined]>;
        extraActions?: Snippet;
        maximize?: () => void;
        close?: () => void;
    } = $props();

    const actions = useActions();
    const instanceId = $props.id();
    const visited = new WeakSet<T>();
    const toolbars = new SvelteMap<T, HTMLDivElement>();
    let tabs = $state<HTMLDivElement>();
    let railWidth = $state(0);
    let tabsWidth = $state(0);
    let overflow = $derived(tabsWidth > railWidth);
    let maximizeLabel = $derived($t(maximized ? 'workbench.panel.restore' : 'workbench.panel.maximize'));
    let closeLabel = $derived($t('workbench.panel.close'));

    $effect(() => {
        if (!open || !selected) return;
        visited.add(selected);
        if (railWidth && tabsWidth > railWidth) {
            tabs?.querySelector('[role="tab"][aria-selected="true"]')?.scrollIntoView({
                block: 'nearest',
                inline: 'nearest',
            });
        }
    });

    function attachToolbar(node: HTMLDivElement, entry: T) {
        toolbars.set(entry, node);
        return { destroy: () => toolbars.delete(entry) };
    }
</script>

<Tabs.Root
    value={selected?.id ?? ''}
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
                        {#each panels as entry (entry)}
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
                        {#each panels as entry (entry)}
                            <DropdownMenuItem onSelect={() => select(entry.id)}>
                                {#if entry.icon}<entry.icon />{/if}
                                <span class="truncate">{$t(entry.title)}</span>
                            </DropdownMenuItem>
                        {/each}
                    </DropdownMenuContent>
                </DropdownMenu>
            {/if}
        </div>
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
    {#each panels as entry (entry)}
        {@const visible = open && selected === entry}
        <div
            role="tabpanel"
            id={instanceId + entry.id + '-content'}
            aria-labelledby={instanceId + entry.id}
            hidden={!visible}
            class={['min-h-0 min-w-0 overflow-hidden', !visible && 'hidden']}
            inert={!visible}
        >
            {#if visible || visited.has(entry)}
                <div class="flex h-full min-h-0 flex-col">
                    {#if entry.toolbar}
                        <div
                            use:attachToolbar={entry}
                            hidden={!visible}
                            class="milo-panel-toolbar-surface shrink-0 empty:hidden"
                        ></div>
                    {/if}
                    <div class="min-h-0 flex-1 overflow-hidden">
                        {#if renderContent}{@render renderContent(
                                entry,
                                visible,
                                visible ? toolbars.get(entry) : undefined
                            )}
                        {:else if 'component' in entry || 'load' in entry}
                            <ContributionContent
                                entry={entry as unknown as Panel}
                                props={{ visible, toolbar: visible ? toolbars.get(entry) : undefined }}
                            />
                        {/if}
                    </div>
                </div>
            {/if}
        </div>
    {/each}
</Tabs.Root>
