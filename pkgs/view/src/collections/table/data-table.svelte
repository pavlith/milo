<script lang="ts" module>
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

    export interface TableSort {
        column: string;
        direction: "ascending" | "descending";
    }
</script>

<script lang="ts" generics="T">
    import type { Snippet } from "svelte";
    import type { HTMLTableAttributes } from "svelte/elements";
    import { Button } from "@milo-platform/ui/button";

    let { items, columns, keyOf, cell, rowClass, selected, selection, actions, sort, sortBy,
        scroll = true, sticky, minWidth, ...attributes }: Omit<HTMLTableAttributes, "children"> & {
        items: readonly T[];
        columns: readonly TableColumn[];
        keyOf: (item: T) => string | number;
        cell: Snippet<[T, TableColumn]>;
        rowClass?: (item: T) => string | undefined;
        selected?: (item: T) => boolean;
        selection?: { label: string; render: Snippet<[T]> };
        actions?: { label: string; render: Snippet<[T]>; header?: Snippet };
        sort?: TableSort;
        sortBy?: (sort: TableSort) => void;
        scroll?: boolean;
        sticky?: boolean;
        minWidth?: string;
    } = $props();

    function sortColumn(column: string) {
        sortBy?.({ column, direction: sort?.column === column && sort.direction === "ascending" ? "descending" : "ascending" });
    }
</script>

{#snippet table()}
    <table {...attributes} class={["data-table", attributes.class]} class:sticky style:min-inline-size={minWidth}>
        <colgroup>
            {#if selection}<col />{/if}
            {#each columns as column (column.id)}
                <col data-column-id={column.id} style:width={column.width} />
            {/each}
            {#if actions}<col />{/if}
        </colgroup>
        <thead>
            <tr>
                {#if selection}<th scope="col" class="control selection-control">{selection.label}</th>{/if}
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
                    <th scope="col" class="control actions-control" aria-label={actions.header ? actions.label : undefined}>
                        {#if actions.header}{@render actions.header()}{:else}{actions.label}{/if}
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

{#if scroll}
    <!-- svelte-ignore a11y_no_noninteractive_tabindex (keyboard access to the named scroll region) -->
    <div class="scroll" role={attributes["aria-label"] ? "region" : undefined} aria-label={attributes["aria-label"]}
        tabindex={attributes["aria-label"] ? 0 : undefined}>
        {@render table()}
    </div>
{:else}
    {@render table()}
{/if}

<style>
    .scroll { min-inline-size: 0; max-inline-size: 100%; max-block-size: 100%; overflow: auto; }
    .scroll:focus-visible { outline: var(--milo-focus-width) solid var(--ring); outline-offset: -2px; }
    .data-table { width: 100%; border-collapse: separate; border-spacing: 0; }
    th, td { padding: var(--milo-space-2) var(--milo-space-3); border-block-end: var(--milo-border-width) solid var(--border); text-align: start; overflow-wrap: anywhere; }
    td { block-size: var(--milo-row); box-sizing: border-box; }
    th :global(button), td :global(button) { max-inline-size: 100%; white-space: normal; text-align: start; }
    .control { width: 1%; }
    .sticky th { position: sticky; inset-block-start: 0; z-index: 1; background: var(--background); }
    th :global(.sort-button) { justify-content: flex-start; min-inline-size: 0; padding-inline: var(--milo-space-2); }
    .sort-title { min-inline-size: 0; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
    .sort-indicator { flex: none; font-size: var(--milo-font-size); }
    .sort-indicator.unsorted { opacity: .65; }
    tr[data-selected] td { background: var(--selection); color: var(--selection-foreground); }
</style>
