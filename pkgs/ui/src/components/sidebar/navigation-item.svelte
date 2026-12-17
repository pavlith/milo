<script lang="ts">
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import Ellipsis from "@lucide/svelte/icons/ellipsis";
    import SidebarActionMenu from "./sidebar-action-menu.svelte";
    import SidebarIconAction from "./sidebar-icon-action.svelte";
    import { ContextMenu, ContextMenuContent, ContextMenuItem, ContextMenuTrigger } from "../context-menu/index.ts";
    import type { SidebarControl } from "./sidebar-actions.ts";
    import type { Snippet } from "svelte";
    import type { HTMLButtonAttributes } from "svelte/elements";

    let { label, selected, expanded, controls, icon, count, countLabel, badge, leadingControl, actions, actionItems = [], actionPolicy = "hover-focus",
        labelEditor, overflowLabel, overflowVisibility = "always", busy, variant = "item", contextMenu, lazy, children, ...attributes }: HTMLButtonAttributes & {
        label: string;
        labelEditor?: Snippet;
        selected?: boolean;
        expanded?: boolean;
        controls?: string;
        icon?: Snippet;
        count?: number;
        countLabel?: string;
        badge?: Snippet;
        leadingControl?: Snippet;
        actions?: Snippet;
        actionItems?: readonly SidebarControl[];
        actionPolicy?: "always" | "hover-focus" | "overflow";
        overflowLabel?: string;
        overflowVisibility?: "always" | "hover-focus";
        busy?: boolean;
        variant?: "item" | "section";
        contextMenu?: boolean;
        lazy?: boolean;
        children?: Snippet;
    } = $props();
    let menuOpen = $state(false);
    let contextOpen = $state(false);
    let contextTrigger = $state<HTMLElement | null>(null);
    let pendingAction: SidebarControl | undefined;
    let controlsForRow = $derived(actionItems.map((action) => ({
        ...action,
        visibility: action.visibility ?? (actionPolicy === "overflow" ? "always" as const : actionPolicy),
        disabled: action.disabled || !!attributes.disabled || busy,
    })));

    function finishContextAction(event: Event) {
        const action = pendingAction;
        pendingAction = undefined;
        if (!action || !contextTrigger) return;
        event.preventDefault();
        contextTrigger.focus();
        action.run(contextTrigger);
    }

    function handleRowKey(event: KeyboardEvent & { currentTarget: HTMLButtonElement }, trigger?: HTMLButtonAttributes) {
        if (!event.defaultPrevented && !event.repeat && !event.altKey && !event.ctrlKey && !event.metaKey && !event.shiftKey) {
            const action = controlsForRow.find(item => item.shortcut === event.key && !item.disabled && !item.loading);
            if (action) {
                event.preventDefault();
                action.run(event.currentTarget);
                return;
            }
        }
        trigger?.onkeydown?.(event);
        if (!event.defaultPrevented) attributes.onkeydown?.(event);
    }

    function openContextMenu(event: KeyboardEvent) {
        if (!(event.key === "ContextMenu" || (event.shiftKey && event.key === "F10")) || !contextTrigger) return;
        const bounds = contextTrigger.getBoundingClientRect();
        event.preventDefault();
        contextTrigger.dispatchEvent(new MouseEvent("contextmenu", {
            bubbles: true, cancelable: true, clientX: bounds.left, clientY: bounds.bottom,
        }));
    }
</script>

{#snippet item(trigger?: HTMLButtonAttributes)}
    {#if labelEditor}
        <div class="navigation-item" data-page-editing>{#if icon}<span class="row-icon" aria-hidden="true">{@render icon()}</span>{/if}{@render labelEditor()}</div>
    {:else}
    <button type="button" {...trigger} {...attributes} class={["ui-focus navigation-item", variant === "section" && "section", attributes.class]}
        aria-busy={busy || undefined} aria-current={selected ? "page" : undefined} aria-expanded={expanded} aria-controls={controls} title={attributes.title ?? label}
        aria-keyshortcuts={controlsForRow.map(action => action.shortcut).filter(Boolean).join(" ") || attributes["aria-keyshortcuts"]}
        onkeydown={(event) => handleRowKey(event, trigger)} data-selected={selected || undefined}
        data-disclosure-icon={expanded !== undefined && !!icon || undefined}>
        {#if expanded !== undefined}
            <span class="disclosure" aria-hidden="true"><ChevronRight /></span>
        {/if}
        {#if icon}<span class="row-icon" aria-hidden="true">{@render icon()}</span>{/if}
        <span class="label">{label}</span>
        {#if count !== undefined}<span class="count" aria-label={countLabel} title={countLabel ?? String(count)}>{count}</span>{/if}
        {#if badge}<span class="badge">{@render badge()}</span>{/if}
    </button>
    {/if}
{/snippet}

{#if leadingControl || actions || actionItems.length || children}
    <div class="node">
        <div class="row" data-sidebar-action-scope data-menu-open={menuOpen || contextOpen} data-selected={selected || undefined}>
            {#if leadingControl}<div class="row-prefix">{@render leadingControl()}</div>{/if}
            {#if contextMenu && controlsForRow.length && !labelEditor}
                <ContextMenu bind:open={contextOpen}>
                    <ContextMenuTrigger bind:ref={contextTrigger} disabled={!!attributes.disabled} tabindex={attributes.tabindex ?? 0}
                        aria-haspopup="menu" onkeydown={openContextMenu}>
                        {#snippet child({ props })}{@render item(props)}{/snippet}
                    </ContextMenuTrigger>
                    <ContextMenuContent onCloseAutoFocus={finishContextAction}>
                        {#each controlsForRow as action (action.id)}
                            <ContextMenuItem disabled={action.disabled || action.loading} variant={action.destructive ? "destructive" : "default"}
                                onSelect={() => { pendingAction = action; }}>
                                {#if action.icon}<action.icon aria-hidden="true" />{/if}
                                <span class="min-w-0 truncate" title={action.label}>{action.label}</span>
                            </ContextMenuItem>
                        {/each}
                    </ContextMenuContent>
                </ContextMenu>
            {:else}
                {@render item()}
            {/if}
            {#if actions || actionItems.length}
                <div class="row-actions">
                    {@render actions?.()}
                    {#if actionPolicy === "overflow" && actionItems.length}
                        <SidebarActionMenu label={overflowLabel ?? label} icon={Ellipsis} actions={controlsForRow} visibility={overflowVisibility} bind:open={menuOpen} />
                    {:else}
                        {#each controlsForRow as action (action.id)}<SidebarIconAction {action} />{/each}
                    {/if}
                </div>
            {/if}
        </div>
        {#if children}
            <div id={controls} class="nested" hidden={expanded === false}>
                {#if !lazy || expanded !== false}{@render children()}{/if}
            </div>
        {/if}
    </div>
{:else}
    {@render item()}
{/if}

<style>
    .node, .row, .navigation-item { min-inline-size: 0; }
    .row {
        gap: 0;
        border-radius: var(--milo-radius-control);
    }
    .row:is(:has(.row-actions), :has(.row-prefix)):is(:hover, :focus-within, [data-menu-open="true"]):not(:has(.navigation-item:disabled)) {
        background: var(--sidebar-accent);
        color: var(--sidebar-accent-foreground);
    }
    .row:is(:has(.row-actions), :has(.row-prefix))[data-selected] { background: var(--selection); color: var(--selection-foreground); }
    .row > .navigation-item { flex: 1 1 0; inline-size: auto; }
    .row:is(:has(.row-actions), :has(.row-prefix)) > .navigation-item { background: transparent; color: inherit; }
    .row:has(.row-prefix) > .navigation-item { padding-inline-start: var(--milo-sidebar-tree-padding, var(--milo-sidebar-row-padding)); }
    .row-prefix { display: flex; align-items: center; justify-content: center; flex: none; inline-size: var(--milo-sidebar-disclosure-size); }
    .row-actions {
        display: flex; flex: none; align-items: center;
        gap: var(--milo-sidebar-row-gap);
        padding-inline-end: var(--milo-space-1);
    }
    .row:has(.row-actions) > .navigation-item { padding-inline-end: var(--milo-space-1); }
    .row[data-selected] .row-actions :global(.milo-ui-button-ghost:not(:disabled, [aria-disabled="true"])) {
        --milo-button-hover: color-mix(in srgb, currentColor 10%, transparent);
        --milo-button-hover-color: currentColor;
    }
    .row, .navigation-item { display: flex; align-items: center; }
    .navigation-item { gap: var(--milo-sidebar-label-gap); }
    .navigation-item {
        box-sizing: border-box;
        inline-size: 100%;
        min-block-size: var(--milo-sidebar-row, var(--milo-row));
        padding: var(--milo-space-1) var(--milo-sidebar-row-padding);
        border: 0;
        border-radius: var(--milo-radius-control);
        background: transparent;
        color: inherit;
        font: inherit;
        text-align: start;
        cursor: pointer;
    }
    .navigation-item:not(:disabled):hover { background: var(--sidebar-accent); color: var(--sidebar-accent-foreground); }
    .navigation-item[data-selected], .navigation-item[data-selected]:hover { background: var(--selection); color: var(--selection-foreground); }
    .section { font-weight: 600; }
    /* A section with an icon occupies the same leading columns as a tree row. */
    .navigation-item[data-disclosure-icon] { padding-inline-start: 0; }
    .navigation-item[data-disclosure-icon] > .disclosure {
        inline-size: var(--milo-sidebar-disclosure-size);
        margin-inline-end: calc(var(--milo-sidebar-row-padding) - var(--milo-sidebar-label-gap));
    }
    /* Rotate a real, scoped DOM element rather than the icon component. */
    .disclosure {
        display: grid;
        place-items: center;
        flex: none;
        inline-size: var(--milo-icon-size);
        block-size: var(--milo-icon-size);
        transition: transform var(--milo-motion-normal) ease-out;
    }
    .navigation-item[aria-expanded="true"] > .disclosure { transform: rotate(90deg); }
    .navigation-item:disabled { opacity: var(--milo-disabled-opacity); cursor: default; }
    .navigation-item :global(svg) { flex-shrink: 0; inline-size: var(--milo-icon-size); block-size: var(--milo-icon-size); }
    .navigation-item[data-page-editing] { padding-block: 0; }
    .row-icon { display: inline-flex; align-items: center; justify-content: center; flex: none; inline-size: var(--milo-icon-size); block-size: var(--milo-icon-size); font-size: var(--milo-icon-size); line-height: 1; }
    .label { flex: 1; min-inline-size: 0; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
    .count, .badge {
        flex: 0 1 auto;
        min-inline-size: 0;
        overflow: hidden;
        white-space: nowrap;
        text-overflow: ellipsis;
        font-size: var(--milo-text-caption);
    }
    .count { max-inline-size: min(35%, 6em); font-variant-numeric: tabular-nums; }
    .badge { max-inline-size: min(35%, 8rem); }
    .nested {
        min-inline-size: 0;
        padding-block-start: var(--milo-sidebar-row-gap);
        padding-inline-start: clamp(0px, calc(100% - var(--milo-sidebar-branch-min)), var(--milo-sidebar-indent));
    }
    @media (prefers-reduced-motion: reduce) {
        .disclosure { transition: none; }
    }
</style>
