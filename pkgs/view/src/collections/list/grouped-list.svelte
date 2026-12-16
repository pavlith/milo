<script lang="ts" generics="T">
    import type { Snippet } from "svelte";
    import { groupBy } from "../../state/grouping";
    import { SectionHeader } from "@milo-platform/ui/section";
    import ListView from "./list-view.svelte";
    let { items, group, title, keyOf, row, isExpanded, onToggle, countLabel }: {
        items: readonly T[];
        group: (item: T) => string;
        title: (group: string) => string;
        keyOf: (item: T) => string | number;
        row: Snippet<[T]>;
        isExpanded?: (group: string) => boolean;
        onToggle?: (group: string) => void;
        countLabel?: (loaded: number) => string;
    } = $props();
    const id = $props.id();
    let groups = $derived([...groupBy(items, group)]);
</script>

{#each groups as [key, entries] (key)}
    {@const open = isExpanded?.(key) ?? true}
    {@const controls = id + "-" + encodeURIComponent(key)}
    <section aria-label={title(key)}>
        {#if onToggle}
            <SectionHeader title={title(key)} description={countLabel?.(entries.length)}
                collapse={{ expanded: open, controls, toggle: () => onToggle?.(key) }} />
            <div id={controls} hidden={!open}>
                {#if open}<ListView items={entries} {keyOf} {row} />{/if}
            </div>
        {:else}
            <h3>{title(key)}</h3>
            <ListView items={entries} {keyOf} {row} />
        {/if}
    </section>
{/each}
