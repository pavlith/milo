<script lang="ts">
    import ContributionContent from "@milo-platform/workbench/components/contribution-content.svelte";
    import { horizontalScroll } from "@milo-platform/workbench/components/horizontal-scroll";
    import { Button } from "@milo-platform/ui/button";
    import {
        DropdownMenu,
        DropdownMenuContent,
        DropdownMenuItem,
        DropdownMenuTrigger,
    } from "@milo-platform/ui/dropdown-menu";
    import * as Tabs from "@milo-platform/ui/tabs";
    import type { Panel } from "@milo-platform/workbench/contributions";
    import { useWorkbenchPresentation } from "@milo-platform/workbench/components/context";
    const { translate: t } = useWorkbenchPresentation();
    import { useActions } from "@milo-platform/workbench/actions/context";
    import { actionIDs, paneAction } from "@milo-platform/workbench/actions/ids";
    import { ChevronDown, Maximize2, Minimize2, X } from "@lucide/svelte";
    import { SvelteMap } from "svelte/reactivity";

    let {
        panels,
        selected,
        select,
        open,
        maximized,
    }: {
        panels: readonly Panel[];
        selected?: Panel;
        select: (id: string) => void;
        open: boolean;
        maximized: boolean;
    } = $props();

    const actions = useActions();
    const visited = new WeakSet<Panel>();
    const toolbars = new SvelteMap<Panel, HTMLDivElement>();
    let tabs = $state<HTMLDivElement>();
    let railWidth = $state(0);
    let tabsWidth = $state(0);
    let overflow = $derived(tabsWidth > railWidth);
    let maximizeLabel = $derived($t(maximized ? "workbench.panel.restore" : "workbench.panel.maximize"));
    let closeLabel = $derived($t("workbench.panel.close"));

    $effect(() => {
        if (!open || !selected) return;
        visited.add(selected);
        if (railWidth && tabsWidth > railWidth) {
            tabs?.querySelector('[role="tab"][aria-selected="true"]')?.scrollIntoView({
                block: "nearest",
                inline: "nearest",
            });
        }
    });

    function attachToolbar(node: HTMLDivElement, entry: Panel) {
        toolbars.set(entry, node);
        return { destroy: () => toolbars.delete(entry) };
    }
</script>

<Tabs.Root
    value={selected?.id ?? ""}
    onValueChange={select}
    class="@container/output-panel h-full min-h-0 min-w-0 gap-0 overflow-hidden"
    aria-label={$t("workbench.panel")}
>
    <div class="bg-sidebar flex shrink-0 items-center gap-1 border-b px-1">
        <div class="flex min-w-0 flex-1 items-center" bind:clientWidth={railWidth}>
            <div bind:this={tabs} use:horizontalScroll class="min-w-0 flex-1 scrollbar-thin overflow-x-auto">
                <div class="w-max" bind:clientWidth={tabsWidth}>
                    <Tabs.List variant="line" class="h-7" aria-label={$t("workbench.panel")}>
                        {#each panels as entry (entry)}
                            <Tabs.Trigger value={entry.id} class="h-6 max-w-48 shrink-0" title={$t(entry.title)}>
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
                            <Button {...props} size="icon-xs" variant="ghost" aria-label={$t("workbench.panel.more")}>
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
        <Button
            variant="ghost"
            size="icon-xs"
            title={maximizeLabel}
            aria-label={maximizeLabel}
            aria-pressed={maximized}
            onclick={() => void actions.invoke({ id: actionIDs.maximizePanel })}
        >
            {#if maximized}<Minimize2 />{:else}<Maximize2 />{/if}
        </Button>
        <Button
            variant="ghost"
            size="icon-xs"
            title={closeLabel}
            aria-label={closeLabel}
            onclick={() => void actions.invoke({ id: paneAction("panel") })}
        >
            <X />
        </Button>
    </div>
    {#each panels as entry (entry)}
        {@const visible = open && selected === entry}
        <Tabs.Content value={entry.id} class="min-h-0 min-w-0 overflow-hidden">
            {#if visible || visited.has(entry)}
                <div class="flex h-full min-h-0 flex-col">
                    {#if entry.toolbar}
                        <div
                            use:attachToolbar={entry}
                            hidden={!visible}
                            class="bg-sidebar shrink-0 border-b px-2 py-1 empty:hidden"
                        ></div>
                    {/if}
                    <div class="min-h-0 flex-1 overflow-hidden">
                        <ContributionContent
                            {entry}
                            props={{ visible, toolbar: visible ? toolbars.get(entry) : undefined }}
                        />
                    </div>
                </div>
            {/if}
        </Tabs.Content>
    {/each}
</Tabs.Root>
