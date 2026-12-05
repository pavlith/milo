<script lang="ts" module>
    export interface TableColumn {
        id: string;
        title: string;
        width?: string;
        cellClass?: string;
    }
</script>

<script lang="ts" generics="T">
    import type { Snippet } from "svelte";
    import type { HTMLTableAttributes } from "svelte/elements";

    let { items, columns, keyOf, cell, rowClass, ...attributes }: Omit<HTMLTableAttributes, "children"> & {
        items: readonly T[];
        columns: readonly TableColumn[];
        keyOf: (item: T) => string | number;
        cell: Snippet<[T, TableColumn]>;
        rowClass?: (item: T) => string | undefined;
    } = $props();
</script>

<table {...attributes}>
    <colgroup>
        {#each columns as column (column.id)}
            <col style:width={column.width} />
        {/each}
    </colgroup>
    <thead>
        <tr>
            {#each columns as column (column.id)}
                <th scope="col" class={column.cellClass}>{column.title}</th>
            {/each}
        </tr>
    </thead>
    <tbody>
        {#each items as item (keyOf(item))}
            <tr class={rowClass?.(item)}>
                {#each columns as column (column.id)}
                    <td class={column.cellClass}>{@render cell(item, column)}</td>
                {/each}
            </tr>
        {/each}
    </tbody>
</table>
