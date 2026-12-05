<script lang="ts" generics="T">
    import type { Snippet } from "svelte";
    import type { HTMLAttributes } from "svelte/elements";

    let { items, keyOf, row, ...attributes }: Omit<HTMLAttributes<HTMLUListElement>, "children"> & {
        items: readonly T[];
        keyOf: (item: T) => string | number;
        row: Snippet<[T]>;
    } = $props();
</script>

<ul {...attributes}>
    {#each items as item (keyOf(item))}
        {@render row(item)}
    {/each}
</ul>
