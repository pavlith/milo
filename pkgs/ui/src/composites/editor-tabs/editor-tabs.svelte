<script lang="ts" generics="T">
    import { tick, type Snippet } from "svelte";
    import { tabNavigationTarget } from "./keyboard";
    import PinIcon from "@lucide/svelte/icons/pin";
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
        dragEnd,
        drop,
        promote,
        pinned,
        preview,
        stateLabel,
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
        pinned?: (item: T) => boolean;
        preview?: (item: T) => boolean;
        promote?: (item: T) => unknown;
        stateLabel?: (item: T) => string;
        dragEnd?: (event: DragEvent) => void;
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
            (root?.querySelector<HTMLElement>('[role="tab"][aria-selected="true"]') ?? root?.querySelector<HTMLElement>('[data-editor-actions]') ?? root)?.focus();
        }
    }
    $effect(() => {
        const key = activeKey;
        void tick().then(() => {
            if (key) root?.querySelector<HTMLElement>('[data-editor-tab-button="' + CSS.escape(key) + '"]')?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
        });
    });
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
                        <div class="editor-tab group/tab" data-tab={keyOf(item)} class:active={keyOf(item) === activeKey} class:focused>
                            <Tabs.Trigger
                                value={keyOf(item)}
                                title={titleOf(item)}
                                data-editor-tab-button={keyOf(item)}
                                aria-pressed={keyOf(item) === activeKey}
                                aria-label={stateLabel?.(item) ?? titleOf(item)}
                                onkeydowncapture={(event) => {
                                    if (!['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(event.key)) return;
                                    const key = tabNavigationTarget(items.map(keyOf), keyOf(item), event, getComputedStyle(event.currentTarget).direction === 'rtl');
                                    // Preserve modified browser keys while keeping the primitive from handling them.
                                    event.stopPropagation();
                                    if (key) {
                                        event.preventDefault();
                                        root?.querySelector<HTMLElement>('[data-editor-tab-button="' + CSS.escape(key) + '"]')?.focus();
                                    }
                                }}
                                ondblclick={() => promote?.(item)}
                                onauxclick={(event) => { if (event.button === 1) { event.preventDefault(); void close(item); } }}
                                ondragend={dragEnd}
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
                                <span class="flex min-w-0 items-center gap-1.5 truncate" class:italic={preview?.(item)}>{#if renderLabel}{@render renderLabel(item)}{:else}{titleOf(item)}{/if}</span>
                                {#if pinned?.(item)}<PinIcon class="size-3 shrink-0" aria-hidden="true" />{/if}
                                {#if dirty?.(item)}<span aria-hidden="true">•</span>{/if}
                            </Tabs.Trigger>
                            <Button
                                size="icon-xs"
                                variant="ghost"
                                aria-label={closeLabel(item)}
                                class={keyOf(item) !== activeKey && !dirty?.(item) ? 'opacity-0 group-focus-within/tab:opacity-100 group-hover/tab:opacity-100' : undefined}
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
