<script lang="ts">
    import type { ComponentProps, Snippet } from "svelte";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import ColumnManager from "../collections/table/column-manager.svelte";

    let { label, primary, search, filters, columns, sort, view, actions, bulk, compact = false, busy, class: className }: {
        label: string;
        primary?: Snippet;
        search?: Snippet;
        filters?: Snippet;
        columns?: ComponentProps<typeof ColumnManager>;
        sort?: Snippet;
        view?: Snippet;
        actions?: Snippet;
        bulk?: Snippet;
        compact?: boolean;
        busy?: boolean;
        class?: string;
    } = $props();
</script>

{#if primary || search || filters || columns || sort || view || actions}
    <Toolbar aria-label={label} {busy} class={["directory-toolbar", compact && "directory-toolbar-compact", className].filter(Boolean).join(" ")}>
        {#if primary}<div class="primary">{@render primary()}</div>{/if}
        {#if search}<div class="search">{@render search()}</div>{/if}
        {#if filters || columns || sort || view || actions}
            <div class="controls">
                {@render filters?.()}
                {#if columns}<ColumnManager {...columns} />{/if}
                {@render sort?.()}
                {@render view?.()}
                {@render actions?.()}
            </div>
        {/if}
    </Toolbar>
{/if}
{@render bulk?.()}

<style>
    .primary, .controls { display: flex; align-items: center; flex-wrap: wrap; gap: var(--milo-space-2); min-inline-size: 0; }
    .search { flex: 1 1 12rem; min-inline-size: 0; }
    .controls { margin-inline-start: auto; justify-content: flex-end; }
    :global(.directory-toolbar-compact) .controls { flex-wrap: nowrap; gap: var(--milo-space-1); }
</style>
