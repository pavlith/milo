<script lang="ts">
    import type { Snippet } from "svelte";
    let { children, leading, media, trailing, secondary, selected = false }: {
        children: Snippet;
        leading?: Snippet;
        media?: Snippet;
        trailing?: Snippet;
        secondary?: Snippet;
        selected?: boolean;
    } = $props();
</script>

<article class="view-tile" data-selected={selected || undefined}>
    {#if leading}<div class="leading">{@render leading()}</div>{/if}
    {#if media}<div class="media">{@render media()}</div>{/if}
    <div class="identity">
        <div class="main">{@render children()}</div>
        {#if trailing}<div class="trailing">{@render trailing()}</div>{/if}
    </div>
    {#if secondary}<div class="secondary">{@render secondary()}</div>{/if}
</article>

<style>
    .view-tile { min-inline-size: 0; display: grid; align-content: start; gap: var(--milo-space-1);
        padding: var(--milo-space-2); border: var(--milo-border-width) solid var(--border);
        border-radius: var(--milo-radius-control); }
    .view-tile[data-selected] { background: var(--selection); color: var(--selection-foreground); }
    .identity { display: flex; align-items: center; justify-content: space-between; gap: var(--milo-space-1); min-inline-size: 0; }
    .main, .media { min-inline-size: 0; overflow-wrap: anywhere; }
    .main { flex: 1 1 auto; }
    .trailing { flex: none; }
    .secondary { color: var(--muted-foreground); overflow-wrap: anywhere; font-size: var(--milo-text-caption); }
    .view-tile[data-selected] .secondary { color: inherit; }
</style>
