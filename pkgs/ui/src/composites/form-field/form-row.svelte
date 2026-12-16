<script lang="ts">
    import type { Snippet } from "svelte";
    let { children, class: className }: { children: Snippet; class?: string } = $props();
</script>

<div class={["form-row", className]}>{@render children()}</div>

<style>
    .form-row { display: flex; flex-wrap: wrap; align-items: end; gap: var(--milo-space-4); min-inline-size: 0; }
    .form-row > :global(*) { flex: 1 1 min(100%, 10rem); min-inline-size: 0; }
</style>
