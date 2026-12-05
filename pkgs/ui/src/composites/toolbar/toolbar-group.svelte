<script lang="ts">
    import type { Snippet } from "svelte";
    let { children, label }: { children: Snippet; label: string } = $props();
</script>

<div role="group" aria-label={label}>{@render children()}</div>

<style>
    div { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-3); min-inline-size: 0; }
</style>
