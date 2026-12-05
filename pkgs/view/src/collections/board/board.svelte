<script lang="ts" generics="T, K extends string">
    import type { Snippet } from "svelte";
    import { groupBy } from "../../state/grouping";
    import ListView from "../list/list-view.svelte";
    import ListItem from "../list/list-item.svelte";

    let { columns, items, columnOf, keyOf, card }: {
        columns: readonly { value: K; label: string }[];
        items: readonly T[];
        columnOf: (item: T) => K;
        keyOf: (item: T) => string | number;
        card: Snippet<[T]>;
    } = $props();
    let cards = $derived(groupBy(items, columnOf));
    const id = $props.id();
</script>

<div class="board">
    {#each columns as { value, label }, index (value)}
        <section aria-labelledby={id + "-" + index}>
            <h3 id={id + "-" + index}>{label}</h3>
            <ListView items={cards.get(value) ?? []} {keyOf}>
                {#snippet row(item)}
                    <ListItem class="board-card">{@render card(item)}</ListItem>
                {/snippet}
            </ListView>
        </section>
    {/each}
</div>

<style>
    .board {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(min(100%, 12rem), 1fr));
        gap: .75rem;
    }

    section {
        min-width: 0;
        padding: .4rem;
        border-radius: .35rem;
        background: var(--muted);
    }

    .board :global(.board-card) {
        display: grid;
        gap: .25rem;
        padding: .4rem;
        border-radius: .25rem;
        background: var(--background);
        color: var(--foreground);
    }

    .board :global(.board-card + .board-card) {
        margin-block-start: .4rem;
    }
</style>
