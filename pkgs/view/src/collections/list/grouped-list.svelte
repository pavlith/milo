<script lang="ts" generics="T">
    import type { Snippet } from "svelte";
    import { groupBy } from "../../state/grouping";
    import ListView from "./list-view.svelte";
    let { items, group, title, keyOf, row }: {
        items: readonly T[];
        group: (item: T) => string;
        title: (group: string) => string;
        keyOf: (item: T) => string | number;
        row: Snippet<[T]>;
    } = $props();
    let groups = $derived([...groupBy(items, group)]);
</script>

{#each groups as [key, entries] (key)}
    <section aria-label={title(key)}>
        <h3>{title(key)}</h3>
        <ListView items={entries} {keyOf} {row} />
    </section>
{/each}
