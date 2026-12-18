<script lang="ts" generics="T">
    import { tick, type Snippet } from "svelte";
    import XIcon from "@lucide/svelte/icons/x";
    import * as Tabs from "../../components/tabs/index.js";
    import { Button } from "../../components/button/index.js";
    import EditorToolbar from "./editor-toolbar.svelte";

    let {
        items,
        keyOf,
        titleOf,
        activeKey,
        label,
        toolbarLabel,
        closeLabel,
        select,
        close,
        dirty,
        renderLabel,
        wrapTab,
        actions,
        children,
        dragStart,
        drop,
        focused = false,
    }: {
        items: readonly T[];
        keyOf: (item: T) => string;
        titleOf: (item: T) => string;
        activeKey?: string;
        label: string;
        toolbarLabel: string;
        closeLabel: (item: T) => string;
        select: (item: T) => unknown;
        close: (item: T) => unknown;
        dirty?: (item: T) => boolean;
        focused?: boolean;
        renderLabel?: Snippet<[T]>;
        wrapTab?: Snippet<[T, Snippet]>;
        actions?: Snippet;
        children: Snippet;
        dragStart?: (event: DragEvent, item: T) => void;
        drop?: (event: DragEvent, index: number) => void;
    } = $props();
    let root = $state<HTMLDivElement | null>(null);
    async function requestClose(item: T, event: MouseEvent) {
        const source = event.currentTarget as HTMLElement;
        await close(item);
        await tick();
        if (!source.isConnected && document.activeElement === document.body) {
            root?.querySelector<HTMLElement>('[role="tab"][aria-selected="true"]')?.focus();
        }
    }
</script>

<Tabs.Root
    bind:ref={root}
    value={activeKey ?? ""}
    activationMode="automatic"
    onValueChange={(key) => {
        const item = items.find((item) => keyOf(item) === key);
        if (item !== undefined) void select(item);
    }}
    class="h-full min-h-0 min-w-0 gap-0"
>
    <EditorToolbar label={toolbarLabel}>
        {#snippet tabs()}
            <Tabs.List
                aria-label={label}
                variant="line"
                class="h-auto w-max min-w-full justify-start gap-0 rounded-none p-0"
            >
                {#each items as item, index (keyOf(item))}
                    {#snippet tab()}
                        <div class="editor-tab" class:active={keyOf(item) === activeKey} class:focused>
                            <Tabs.Trigger
                                value={keyOf(item)}
                                title={titleOf(item)}
                                draggable={!!dragStart}
                                class="h-full flex-none rounded-none px-3 shadow-none data-[state=active]:bg-transparent"
                                ondragstart={(event) => dragStart?.(event, item)}
                                ondragover={(event) => {
                                    if (drop) event.preventDefault();
                                }}
                                ondrop={(event) => {
                                    if (drop) {
                                        event.stopPropagation();
                                        drop(event, index);
                                    }
                                }}
                            >
                                {#if renderLabel}{@render renderLabel(item)}{:else}{titleOf(item)}{/if}
                                {#if dirty?.(item)}<span aria-hidden="true">•</span>{/if}
                            </Tabs.Trigger>
                            <Button
                                size="icon-xs"
                                variant="ghost"
                                aria-label={closeLabel(item)}
                                onclick={(event: MouseEvent) => requestClose(item, event)}
                            >
                                <XIcon />
                            </Button>
                        </div>
                    {/snippet}
                    {#if wrapTab}{@render wrapTab(item, tab)}{:else}{@render tab()}{/if}
                {/each}
            </Tabs.List>
        {/snippet}
        {#snippet children()}{@render actions?.()}{/snippet}
    </EditorToolbar>
    <Tabs.Content value={activeKey ?? ""} class="flex min-h-0 flex-1 flex-col" tabindex={-1}>
        {@render children()}
    </Tabs.Content>
</Tabs.Root>

<style>
    .editor-tab {
        display: flex;
        align-items: center;
        height: var(--milo-editor-tab-height, 32px);
        white-space: nowrap;
        border-inline-end: 1px solid var(--border);
        border-block-start: 2px solid transparent;
        padding-inline-end: 6px;
        color: var(--muted-foreground);
    }
    .active {
        background: var(--editor-tabs-active-background, var(--background));
        color: var(--foreground);
    }
    .active.focused {
        border-block-start-color: var(--primary);
    }
</style>
