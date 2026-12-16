<script lang="ts">
    import type { Snippet } from "svelte";
    let { children, stacked = false }: { children: Snippet; stacked?: boolean } = $props();
</script>

<dl class:stacked>{@render children()}</dl>

<style>
    dl { display: grid; margin: 0; }
    dl > :global(div) {
        display: grid;
        grid-template-columns: minmax(0, 1fr) minmax(0, 2fr);
        align-items: start;
        gap: var(--milo-space-3);
        padding-block: var(--milo-space-2);
        overflow-wrap: anywhere;
    }
    dl > :global(div + div) { border-block-start: var(--milo-border-width) solid var(--border); }
    .stacked > :global(div) { grid-template-columns: minmax(0, 1fr); gap: var(--milo-space-1); }
    dl > :global(div > dt) { color: var(--muted-foreground); font-size: var(--milo-text-caption); }
    dl > :global(div > dd) { margin: 0; min-inline-size: 0; white-space: pre-wrap; }
</style>
