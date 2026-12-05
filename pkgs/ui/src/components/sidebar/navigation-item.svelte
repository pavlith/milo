<script lang="ts">
    import type { Snippet } from "svelte";
    import type { HTMLButtonAttributes } from "svelte/elements";

    let { label, selected, expanded, controls, icon, count, countLabel, badge, actions, children, ...attributes }: HTMLButtonAttributes & {
        label: string;
        selected?: boolean;
        expanded?: boolean;
        controls?: string;
        icon?: Snippet;
        count?: number;
        countLabel?: string;
        badge?: Snippet;
        actions?: Snippet;
        children?: Snippet;
    } = $props();
</script>

{#snippet item()}
    <button type="button" {...attributes} class={["ui-focus navigation-item", attributes.class]}
        aria-current={selected ? "page" : undefined} aria-expanded={expanded} aria-controls={controls} title={attributes.title ?? label}
        data-selected={selected || undefined}>
        {@render icon?.()}
        <span class="label">{label}</span>
        {#if count !== undefined}<span class="count" aria-label={countLabel}>{count}</span>{/if}
        {@render badge?.()}
    </button>
{/snippet}

{#if actions || children}
    <div class="node">
        <div class="row">{@render item()}{@render actions?.()}</div>
        {#if children}<div id={controls} class="nested" hidden={expanded === false}>{@render children()}</div>{/if}
    </div>
{:else}
    {@render item()}
{/if}

<style>
    .node, .row, .navigation-item { min-inline-size: 0; }
    .row, .navigation-item { display: flex; align-items: center; gap: var(--milo-space-3); }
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
    .navigation-item:disabled { opacity: .5; cursor: default; }
    .navigation-item :global(svg) { flex-shrink: 0; }
    .label { flex: 1; min-inline-size: 0; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
    .count { flex: none; font-size: var(--milo-text-caption); font-variant-numeric: tabular-nums; }
    .nested { padding-inline-start: var(--milo-space-6); }
</style>
