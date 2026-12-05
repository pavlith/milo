<script lang="ts">
    import type { Snippet } from "svelte";
    let { master, detail, scroll }: { master: Snippet; detail?: Snippet; scroll?: boolean } = $props();
</script>

<div class="container" class:scroll>
    <div class="master-detail" class:split={detail}>
        <div class="pane">{@render master()}</div>
        {#if detail}<div class="pane">{@render detail()}</div>{/if}
    </div>
</div>

<style>
    .container, .master-detail, .pane { min-inline-size: 0; min-block-size: 0; }
    .container { container-type: inline-size; }
    .master-detail { display: grid; align-items: start; gap: var(--milo-space-8); }
    .scroll { block-size: 100%; overflow: auto; }
    @container (min-width: 56rem) {
        .split { grid-template-columns: minmax(0, 3fr) minmax(0, 2fr); }
        .scroll .split { block-size: 100%; align-items: stretch; grid-template-rows: minmax(0, 1fr); }
        .scroll .split > .pane { overflow: auto; }
    }
</style>
