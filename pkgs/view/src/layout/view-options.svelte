<script lang="ts">
    import type { Snippet } from "svelte";
    let { label, children, class: classes }: { label: string; children: Snippet; class?: string } = $props();
</script>

<div class={["view-options", classes]} role="group" aria-label={label}>{@render children()}</div>

<style>
    .view-options { display: flex; flex-wrap: wrap; align-items: end; gap: .5rem; }
</style>
