<script lang="ts" generics="T">
    import type { Snippet } from "svelte";
    import type { HTMLAttributes } from "svelte/elements";

    let { items, keyOf, tile, minTileWidth = "10rem", ...attributes }: Omit<HTMLAttributes<HTMLUListElement>, "children"> & {
        items: readonly T[];
        keyOf: (item: T) => string | number;
        tile: Snippet<[T]>;
        minTileWidth?: string;
    } = $props();
</script>

<ul {...attributes} class={["view-grid", attributes.class]} style:--view-grid-min={minTileWidth}>
    {#each items as item (keyOf(item))}
        <li>{@render tile(item)}</li>
    {/each}
</ul>

<style>
    .view-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, var(--view-grid-min)), 1fr));
        gap: var(--milo-space-3); padding: 0; margin: 0; list-style: none; min-inline-size: 0; }
    li { min-inline-size: 0; display: grid; }
</style>
