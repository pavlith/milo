<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import XIcon from "@lucide/svelte/icons/x";

    type Filter = { id: string; label: string; clear: () => void };
    let { label, filters, removeLabel, resetLabel, reset, onRemove, class: className }: {
        label: string;
        filters: readonly Filter[];
        removeLabel: (label: string) => string;
        resetLabel: string;
        reset: () => void;
        onRemove?: (clear: () => void) => void;
        class?: string;
    } = $props();
</script>

{#if filters.length}
    <div class={["directory-filter-chips", className]} role="group" aria-label={label}>
        {#each filters as filter (filter.id)}
            <Button class="directory-filter-chip" size="xs" variant="outline" aria-label={removeLabel(filter.label)}
                title={filter.label} onclick={() => onRemove ? onRemove(filter.clear) : filter.clear()}>
                <span>{filter.label}</span><XIcon aria-hidden="true" />
            </Button>
        {/each}
        <Button size="xs" variant="ghost" onclick={reset}>{resetLabel}</Button>
    </div>
{/if}

<style>
    .directory-filter-chips { display: flex; align-items: center; flex-wrap: wrap; gap: var(--milo-space-2); min-inline-size: 0; }
    :global(.directory-filter-chip) { min-inline-size: 0; max-inline-size: min(100%, 16rem); }
    .directory-filter-chips :global(.directory-filter-chip svg) { flex: none; }
    span { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; min-inline-size: 0; }
</style>
