<script lang="ts">
    import type { Snippet } from "svelte";
    let { master, detail }: { master: Snippet; detail?: Snippet } = $props();
</script>

<div class="master-detail" class:split={detail}>
    <div>{@render master()}</div>
    {#if detail}<div>{@render detail()}</div>{/if}
</div>

<style>
    .master-detail, .master-detail > div { min-width: 0; min-height: 0; }
    .master-detail { display: grid; align-items: start; gap: 1rem; }
    @media (min-width: 56rem) {
        .split { grid-template-columns: minmax(0, 3fr) minmax(16rem, 2fr); }
    }
</style>
