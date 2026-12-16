<script lang="ts" generics="T, K extends string">
    import { createCollectionDrag, dropPlacement, type DropPlacement } from "./drag";
    import type { Snippet } from "svelte";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { SectionHeader } from "@milo-platform/ui/section";
    import { groupBy } from "../../state/grouping";
    import ListView from "../list/list-view.svelte";
    import ListItem from "../list/list-item.svelte";

    let { columns, items, columnOf, keyOf, card, showCounts, empty, label, onMove, dragEnabled = false, columnActions, emptyForColumn }: {
        columns: readonly { value: K; label: string; count?: number }[];
        items: readonly T[];
        columnOf: (item: T) => K;
        keyOf: (item: T) => string | number;
        card: Snippet<[T]>;
        showCounts?: boolean;
        empty?: string;
        label?: string;
        dragEnabled?: boolean;
        columnActions?: Snippet<[K]>;
        emptyForColumn?: (column: K) => string;
        onMove?: (item: T, column: K, anchor?: T, placement?: DropPlacement) => void;
    } = $props();
    let cards = $derived(groupBy(items, columnOf));
    const id = $props.id();
    const drag = createCollectionDrag<T>();
    const movable = $derived(dragEnabled && !!onMove);
</script>

<!-- svelte-ignore a11y_no_noninteractive_tabindex (keyboard access to the named scroll region) -->
<div class="board" aria-label={label} role={label ? "region" : undefined} tabindex={label ? 0 : undefined}>
    {#each columns as { value, label: title, count } (value)}
        {@const heading = id + "-" + encodeURIComponent(value)}
        {@const itemsInColumn = cards.get(value) ?? []}
        <section aria-labelledby={heading}
            ondragover={(event) => drag.over(event, movable)}
            ondrop={(event) => drag.drop(event, movable, (source) => onMove?.(source, value))}>
            <SectionHeader titleId={heading} {title} count={showCounts ? count ?? itemsInColumn.length : undefined}>
                {#snippet actions()}{@render columnActions?.(value)}{/snippet}
            </SectionHeader>
            {#if itemsInColumn.length}
                <ListView items={itemsInColumn} {keyOf}>
                    {#snippet row(item)}
                        <ListItem class="board-card" draggable={movable}
                            ondragstart={(event) => { if (movable && event.target === event.currentTarget) drag.start(event, item, movable); }}
                            ondragend={drag.end}
                            ondragover={(event) => drag.over(event, movable)}
                            ondrop={(event) => {
                                const placement = dropPlacement(event);
                                drag.drop(event, movable, (source) => {
                                    if (keyOf(source) !== keyOf(item)) onMove?.(source, value, item, placement);
                                });
                            }}>{@render card(item)}</ListItem>
                    {/snippet}
                </ListView>
            {:else if empty || emptyForColumn}
                <EmptyState class="board-empty" message={emptyForColumn?.(value) ?? empty ?? ""} />
            {/if}
        </section>
    {/each}
</div>

<style>
    .board {
        display: grid;
        grid-auto-columns: minmax(min(85%, 12rem), 1fr);
        grid-auto-flow: column;
        gap: var(--milo-space-4);
        overflow: auto;
        min-inline-size: 0;
        max-block-size: 100%;
        align-items: stretch;
    }
    .board:focus-visible { outline: var(--milo-focus-width) solid var(--ring); outline-offset: -2px; }
    .board > section {
        display: grid;
        align-content: start;
        gap: var(--milo-space-3);
        min-inline-size: 0;
        padding: var(--milo-space-3);
        border-radius: var(--milo-radius-surface);
        background: var(--muted);
    }
    .board :global(.board-card) {
        display: grid;
        min-block-size: var(--milo-row);
        gap: var(--milo-space-2);
        padding: var(--milo-space-3);
        border-radius: var(--milo-radius-control);
        background: var(--background);
        color: var(--foreground);
        overflow-wrap: anywhere;
    }
    .board :global(.board-card[draggable="true"]) { cursor: grab; }
    .board :global(.board-card[draggable="true"]:active) { cursor: grabbing; }
    .board :global(.board-card > *) { min-inline-size: 0; max-inline-size: 100%; }
    .board :global(.board-card + .board-card) { margin-block-start: var(--milo-space-3); }
    .board :global(.board-empty) { color: var(--muted-foreground); }
</style>
