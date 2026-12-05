<script lang="ts">
    import type { Snippet } from "svelte";
    import type { HTMLAttributes } from "svelte/elements";

    let { children, search, overflow, busy, variant = "default", ...attributes }: HTMLAttributes<HTMLDivElement> & {
        children?: Snippet;
        search?: Snippet;
        overflow?: Snippet;
        busy?: boolean;
        variant?: "default" | "chrome";
    } = $props();
</script>

<div {...attributes} class={["milo-toolbar", variant === "chrome" && "chrome", attributes.class]} role="group" aria-busy={busy || undefined}>
    {@render children?.()}
    {#if search}<div class="search">{@render search()}</div>{/if}
    {@render overflow?.()}
</div>

<style>
    .milo-toolbar { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-3); }
    .milo-toolbar:not(.chrome) { min-inline-size: 0; }
    .milo-toolbar:not(.chrome) > :global(*) { max-inline-size: 100%; }
    /* Fixed Workbench rails keep their native geometry and own their overflow. */
    .chrome { flex-wrap: nowrap; gap: var(--milo-toolbar-gap, var(--milo-space-2)); }
    .search { flex: 1 1 12rem; min-inline-size: 0; }
    .milo-toolbar:not(.chrome) > :global([data-slot="button"]) { min-block-size: var(--milo-toolbar-control); white-space: normal; overflow-wrap: anywhere; }
</style>
