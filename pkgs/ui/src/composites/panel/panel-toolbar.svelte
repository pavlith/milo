<script lang="ts">
    import type { Snippet } from "svelte";
    import Toolbar from "../toolbar/toolbar.svelte";

    let { label, children, actions }: { label: string; children: Snippet; actions?: Snippet } = $props();
</script>

<Toolbar class="milo-panel-toolbar" aria-label={label}>
    <div class="filters">{@render children()}</div>
    {#if actions}<div class="actions">{@render actions()}</div>{/if}
</Toolbar>

<style>
    .filters { display: flex; flex: 1 1 12rem; min-inline-size: 0; align-items: center; flex-wrap: wrap; gap: var(--milo-space-2); }
    .actions { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-2); margin-inline-start: auto; }
    .actions > :global([data-slot="button"]) { --milo-button-min: var(--milo-toolbar-control); }
</style>
