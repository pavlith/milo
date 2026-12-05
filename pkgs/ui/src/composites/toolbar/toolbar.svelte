<script lang="ts">
    import type { Snippet } from "svelte";
    import type { HTMLAttributes } from "svelte/elements";

    let { children, search, overflow, busy, ...attributes }: HTMLAttributes<HTMLDivElement> & {
        children?: Snippet;
        search?: Snippet;
        overflow?: Snippet;
        busy?: boolean;
    } = $props();
</script>

<div {...attributes} class={["milo-toolbar", attributes.class]} role="group" aria-busy={busy || undefined}>
    {@render children?.()}
    {#if search}<div class="search">{@render search()}</div>{/if}
    {@render overflow?.()}
</div>

<style>
    .milo-toolbar { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-3); min-inline-size: 0; }
    .milo-toolbar > :global(*) { max-inline-size: 100%; }
    .search { flex: 1 1 12rem; min-inline-size: 0; }
    .milo-toolbar > :global([data-slot="button"]) { min-block-size: var(--milo-toolbar-control); }
</style>
