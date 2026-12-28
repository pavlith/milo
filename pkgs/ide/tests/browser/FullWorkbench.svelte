<script lang="ts">
    import { onDestroy, untrack } from 'svelte';
    import Workbench from '../../src/lib/workbench/Workbench.svelte';
    import { WorkbenchState } from '../../src/lib/workbench/state.svelte';
    let { name }: { name: string } = $props();
    const bench = new WorkbenchState({
        name: untrack(() => name),
        files: [
            { path: 'a.txt', value: 'A' },
            { path: 'b.txt', value: 'B' },
        ],
    });
    onDestroy(() => {
        void bench.disposeRegistrations();
    });
    let mounted = $state(true);
</script>

<section aria-label={name + ' fixture'}>
    <button onclick={() => bench.layout.toggleFocusMode()}>Full focus</button>
    <button onclick={() => bench.layout.toggleZenMode()}>Full Zen</button>
    <button onclick={() => (bench.palette = true)}>Full commands</button>
    <button onclick={() => (mounted = false)}>Unmount full workbench</button>
    {#if mounted}<div style="height: 450px"><Workbench {bench} /></div>{/if}
</section>
