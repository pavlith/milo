<script lang="ts" generics="T">
    import type { Snippet } from "svelte";

    // A disclosure forest with lazily mounted branch content. Callers own
    // expansion, navigation, labels and data loading; native buttons keep
    // their standard keyboard behavior (this is not an ARIA tree widget).
    let {
        items, keyOf, isExpanded, header, branchChildren, footer, branchClass,
    }: {
        items: readonly T[];
        keyOf: (item: T) => string | number;
        isExpanded: (item: T) => boolean;
        header: Snippet<[T, boolean]>;
        branchChildren: Snippet<[T]>;
        footer?: Snippet<[T]>;
        branchClass?: string;
    } = $props();
</script>

{#each items as item (keyOf(item))}
    {@const open = isExpanded(item)}
    <section class={branchClass}>
        {@render header(item, open)}
        {#if open}
            {@render branchChildren(item)}
        {/if}
        {@render footer?.(item)}
    </section>
{/each}
