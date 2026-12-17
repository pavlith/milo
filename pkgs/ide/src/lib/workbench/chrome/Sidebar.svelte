<script lang="ts">
    import Scrollbar from '../../components/layout/Scrollbar.svelte';
    import Explorer from '../../explorer/Explorer.svelte';
    import Search from '../../search/Search.svelte';
    import type { WorkbenchState } from '../state.svelte';
    let { bench }: { bench: WorkbenchState } = $props();
</script>

<aside class="h-full bg-[var(--workbench-sidebar)]">
    <Scrollbar class="h-full" isShowShadow>
        {#if bench.view === 'Explorer'}
            <Explorer {bench} />
        {:else if bench.view === 'Search'}
            <Search {bench} />
        {:else if bench.view}
            {@const view = bench.extensions.views.get(bench.view)}
            {#if view}<view.component {bench} />{/if}
        {/if}
    </Scrollbar>
</aside>
