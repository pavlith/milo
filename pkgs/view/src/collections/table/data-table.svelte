<script lang="ts" module>
    import type { TableSort } from "./column-storage.ts";
    export type { TableSort } from "./column-storage.ts";

    export interface TableColumn {
        id: string;
        title: string;
        width?: string;
        cellClass?: string;
        align?: "start" | "center" | "end";
        sortable?: boolean;
        defaultVisible?: boolean;
        hideable?: boolean;
        reorderable?: boolean;
        previousIds?: readonly string[];
    }

</script>

<script lang="ts" generics="T">
    import type { ComponentProps, Snippet } from "svelte";
    import type { HTMLTableAttributes } from "svelte/elements";
    import { Button } from "@milo-platform/ui/button";
    import { Skeleton } from "@milo-platform/ui/loading-state";
    import CollectionView from "../../layout/collection-view.svelte";

    let { tableId, page, items, columns, keyOf, cell, rowClass, selected, selection, actions, sort, sortBy,
        scroll = true, sticky, minWidth, variant, ...attributes }: Omit<HTMLTableAttributes, "children"> & {
        items: readonly T[];
        tableId?: string;
        page?: Omit<ComponentProps<typeof CollectionView>, "children">;
        columns: readonly TableColumn[];
        keyOf: (item: T) => string | number;
        cell: Snippet<[T, TableColumn]>;
        rowClass?: (item: T) => string | undefined;
        selected?: (item: T) => boolean;
        selection?: { label: string; render: Snippet<[T]>; header?: Snippet; width?: string };
        actions?: { label: string; render: Snippet<[T]>; header?: Snippet; width?: string };
        sort?: TableSort;
        sortBy?: (sort: TableSort) => void;
        scroll?: boolean;
        sticky?: boolean;
        minWidth?: string;
        variant?: "panel";
    } = $props();

    function sortColumn(column: string) {
        sortBy?.({ column, direction: sort?.column === column && sort.direction === "ascending" ? "descending" : "ascending" });
    }
</script>

{#snippet table()}
    <table {...attributes} data-table-id={tableId} class={["data-table", attributes.class]} class:sticky class:panel={variant === "panel"}
        aria-busy={attributes["aria-busy"] ?? (page?.page.loading || undefined)} style:min-inline-size={minWidth}>
        <colgroup>
            {#if selection}<col class="selection-col" style:width={selection.width} />{/if}
            {#each columns as column (column.id)}
                <col data-column-id={column.id} style:width={column.width} />
            {/each}
            {#if actions}<col class:actions-col={!actions.header && !actions.width} style:width={actions.width} />{/if}
        </colgroup>
        <thead>
            <tr>
                {#if selection}
                    <th scope="col" class="control selection-control" aria-label={selection.label} title={selection.label}>
                        {#if selection.header}{@render selection.header()}{/if}
                    </th>
                {/if}
                {#each columns as column (column.id)}
                    {@const direction = sort?.column === column.id ? sort.direction : undefined}
                    <th scope="col" class={column.cellClass} style:text-align={column.align} aria-sort={direction}>
                        {#if column.sortable && sortBy}
                            <Button variant="ghost" size="xs" class="sort-button" title={column.title} onclick={() => sortColumn(column.id)}>
                                <span class="sort-title">{column.title}</span>
                                <span class="sort-indicator" class:unsorted={!direction} aria-hidden="true">
                                    {direction === "ascending" ? "↑" : direction === "descending" ? "↓" : "↕"}
                                </span>
                            </Button>
                        {:else}{column.title}{/if}
                    </th>
                {/each}
                {#if actions}
                    <th scope="col" class="control actions-control" aria-label={actions.label} title={actions.label}>
                        {#if actions.header}{@render actions.header()}{/if}
                    </th>
                {/if}
            </tr>
        </thead>
        <tbody>
            {#each items as item (keyOf(item))}
                <tr class={rowClass?.(item)} data-selected={selected?.(item) || undefined}>
                    {#if selection}<td class="control selection-control">{@render selection.render(item)}</td>{/if}
                    {#each columns as column (column.id)}
                        <td class={column.cellClass} style:text-align={column.align}>{@render cell(item, column)}</td>
                    {/each}
                    {#if actions}<td class="control actions-control">{@render actions.render(item)}</td>{/if}
                </tr>
            {/each}
        </tbody>
    </table>
{/snippet}

{#snippet content()}
{#if scroll}
    <!-- svelte-ignore a11y_no_noninteractive_tabindex (keyboard access to the named scroll region) -->
    <div class="scroll" role={attributes["aria-label"] ? "region" : undefined} aria-label={attributes["aria-label"]}
        tabindex={attributes["aria-label"] ? 0 : undefined}>
        {@render table()}
    </div>
{:else}
    {@render table()}
{/if}
{/snippet}

{#if page}
    <CollectionView {...page} skeleton={page.skeleton ?? tableSkeleton}>{@render content()}</CollectionView>
{:else}
    {@render content()}
{/if}

{#snippet tableSkeleton()}<Skeleton />{/snippet}

<style>
    .scroll { min-inline-size: 0; max-inline-size: 100%; max-block-size: 100%; overflow: auto; }
    .scroll:focus-visible { outline: var(--milo-focus-width) solid var(--ring); outline-offset: -2px; }
    .data-table { width: 100%; border-collapse: separate; border-spacing: 0; }
    th, td { padding: var(--milo-space-2) var(--milo-space-3); border-block-end: var(--milo-border-width) solid var(--border); text-align: start; overflow-wrap: anywhere; }
    td { block-size: var(--milo-row); box-sizing: border-box; transition: background-color var(--milo-motion-fast); }
    thead th { color: var(--muted-foreground); background: var(--muted); font-weight: 600; }
    tbody tr:not([data-selected]):is(:hover, :focus-within) td { background: color-mix(in srgb, var(--accent) 72%, var(--background)); }
    th :global(button), td :global(button) { max-inline-size: 100%; white-space: normal; text-align: start; }
    .control { width: 1%; white-space: nowrap; overflow-wrap: normal; text-align: center; padding-inline: var(--milo-space-2); }
    .selection-col { width: 2rem; }
    .actions-col { width: 2.75rem; }
    th { overflow-wrap: normal; }
    .control :global(button) { white-space: nowrap; }
    .sticky th { position: sticky; inset-block-start: 0; z-index: 1; background: var(--muted); }
    .panel { font-family: var(--milo-font-sans); font-size: var(--milo-font-size); line-height: var(--milo-leading-body); }
    .panel :is(th, td) { padding-inline: var(--milo-space-4); vertical-align: middle; }
    .panel th { block-size: var(--milo-toolbar-control); font-size: var(--milo-text-caption); }
    .panel .selection-control :global(input[type="checkbox"]) {
        display: block;
        inline-size: var(--milo-icon-size);
        block-size: var(--milo-icon-size);
        margin: 0 auto;
    }
    th :global(.sort-button) { justify-content: flex-start; min-inline-size: 0; padding-inline: var(--milo-space-2); }
    .sort-title { min-inline-size: 0; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
    .sort-indicator { flex: none; font-size: var(--milo-font-size); }
    .sort-indicator.unsorted { opacity: .65; }
    tr[data-selected] td { background: var(--selection); color: var(--selection-foreground); }
</style>
