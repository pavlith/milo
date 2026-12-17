<script lang="ts" generics="T">
    import Item from './Item.svelte';
    import type { Snippet } from 'svelte';
    let {
        items,
        label,
        select,
        row,
        empty,
    }: { items: T[]; label: string; select: (item: T) => unknown; row: Snippet<[T]>; empty?: string } =
        $props();
    let selected = $state(0);
    let list: HTMLDivElement;
    let current = $derived(Math.min(selected, items.length - 1));
    export function reset() {
        selected = 0;
        list?.scrollTo(0, 0);
    }
    export function navigate(event: KeyboardEvent) {
        if (!items.length || event.isComposing) return;
        if (event.key === 'Enter') {
            event.preventDefault();
            select(items[current]);
            return;
        }
        if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
        event.preventDefault();
        selected = (current + (event.key === 'ArrowDown' ? 1 : -1) + items.length) % items.length;
        list.children[selected]?.scrollIntoView({ block: 'nearest' });
    }
</script>

<div bind:this={list} class="max-h-[50vh] overflow-auto" role="group" aria-label={label}>
    {#each items as item, i}
        <Item active={current === i} onclick={() => select(item)}>
            {@render row(item)}
        </Item>
    {:else}
        {#if empty}<p class="p-2 text-sm">{empty}</p>{/if}
    {/each}
</div>
