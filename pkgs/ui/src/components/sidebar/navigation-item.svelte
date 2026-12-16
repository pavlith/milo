<script lang="ts">
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import Ellipsis from "@lucide/svelte/icons/ellipsis";
    import SidebarActionMenu from "./sidebar-action-menu.svelte";
    import SidebarIconAction from "./sidebar-icon-action.svelte";
    import type { SidebarControl } from "./sidebar-actions.ts";
    import type { Snippet } from "svelte";
    import type { HTMLButtonAttributes } from "svelte/elements";

    let { label, selected, expanded, controls, icon, count, countLabel, badge, actions, actionItems = [], actionPolicy = "hover-focus",
        overflowLabel, busy, variant = "item", children, ...attributes }: HTMLButtonAttributes & {
        label: string;
        selected?: boolean;
        expanded?: boolean;
        controls?: string;
        icon?: Snippet;
        count?: number;
        countLabel?: string;
        badge?: Snippet;
        actions?: Snippet;
        actionItems?: readonly SidebarControl[];
        actionPolicy?: "always" | "hover-focus" | "overflow";
        overflowLabel?: string;
        busy?: boolean;
        variant?: "item" | "section";
        children?: Snippet;
    } = $props();
    let menuOpen = $state(false);
    let controlsForRow = $derived(actionItems.map((action) => ({
        ...action,
        visibility: action.visibility ?? (actionPolicy === "overflow" ? "always" as const : actionPolicy),
        disabled: action.disabled || !!attributes.disabled || busy,
    })));
</script>

{#snippet item()}
    <button type="button" {...attributes} class={["ui-focus navigation-item", variant === "section" && "section", attributes.class]}
        aria-busy={busy || undefined} aria-current={selected ? "page" : undefined} aria-expanded={expanded} aria-controls={controls} title={attributes.title ?? label}
        data-selected={selected || undefined}>
        {#if icon}{@render icon()}
        {:else if variant === "section" && expanded !== undefined}
            <span class="disclosure" aria-hidden="true"><ChevronRight /></span>
        {/if}
        <span class="label">{label}</span>
        {#if count !== undefined}<span class="count" aria-label={countLabel}>{count}</span>{/if}
        {@render badge?.()}
    </button>
{/snippet}

{#if actions || actionItems.length || children}
    <div class="node">
        <div class="row" data-sidebar-action-scope data-menu-open={menuOpen} data-selected={selected || undefined}>
            {@render item()}
            {#if actions || actionItems.length}
                <div class="row-actions">
                    {@render actions?.()}
                    {#if actionPolicy === "overflow" && actionItems.length}
                        <SidebarActionMenu label={overflowLabel ?? label} icon={Ellipsis} actions={controlsForRow} bind:open={menuOpen} />
                    {:else}
                        {#each controlsForRow as action (action.id)}<SidebarIconAction {action} />{/each}
                    {/if}
                </div>
            {/if}
        </div>
        {#if children}<div id={controls} class="nested" hidden={expanded === false}>{@render children()}</div>{/if}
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
    .row:has(.row-actions):is(:hover, :focus-within, [data-menu-open="true"]) {
        background: var(--sidebar-accent);
        color: var(--sidebar-accent-foreground);
    }
    .row:has(.row-actions)[data-selected] { background: var(--selection); color: var(--selection-foreground); }
    .row:has(.row-actions) > .navigation-item { background: transparent; color: inherit; }
    .row-actions { display: flex; flex: none; align-items: center; padding-inline-end: var(--milo-space-2); }
    .row, .navigation-item { display: flex; align-items: center; }
    .navigation-item { gap: var(--milo-space-3); }
    .navigation-item {
        flex: 1;
        inline-size: 100%;
        min-block-size: var(--milo-row);
        padding: var(--milo-space-1) var(--milo-space-3);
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
    .label { flex: 1; min-inline-size: 0; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
    .count { flex: none; font-size: var(--milo-text-caption); font-variant-numeric: tabular-nums; }
    .nested { padding-inline-start: var(--milo-space-6); }
</style>
