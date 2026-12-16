<script lang="ts" generics="T">
    import type { Snippet } from "svelte";
    import type { HTMLAttributes } from "svelte/elements";

    let { items, keyOf, row, ref = $bindable(null), ...attributes }: Omit<HTMLAttributes<HTMLUListElement>, "children"> & {
        ref?: HTMLUListElement | null;
        items: readonly T[];
        keyOf: (item: T) => string | number;
        row: Snippet<[T]>;
    } = $props();
</script>

<ul {...attributes} bind:this={ref}>
    {#each items as item (keyOf(item))}
        {@render row(item)}
    {/each}
</ul>
