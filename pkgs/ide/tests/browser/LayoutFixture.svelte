<script lang="ts">
    import Renderer from '../../src/lib/layout/renderer.svelte';
    import { LayoutRuntime } from '../../src/lib/layout/runtime.svelte';
    import { projectWorkbenchLayout } from '../../src/lib/layout/projection';
    import type { PaneGroup } from 'paneforge';

    let { name }: { name: string } = $props();
    const runtime = new LayoutRuntime();
    let maximized = $state(false);
    const groups = new Map<string, PaneGroup>();
    let registered = $state(0);
    const tree = $derived(projectWorkbenchLayout(runtime.snapshot(), [1, 2], 'horizontal', maximized));
    function registerGroup(id: string, group: PaneGroup, _element: HTMLElement) {
        groups.set(id, group);
        registered = groups.size;
        return () => {
            if (groups.get(id) === group) groups.delete(id);
            registered = groups.size;
        };
    }
</script>

<section aria-label={name}>
    <button onclick={() => runtime.toggle('primary-sidebar')}>Toggle sidebar</button>
    <button onclick={() => runtime.show('bottom-panel')}>Show panel</button>
    <button onclick={() => maximized = !maximized}>Maximize panel</button>
    <output aria-label="Registered splits">{registered}</output>
    <div style="width: 600px; height: 240px;">
        {#snippet region(id: string)}
            <div data-testid={id}>{id}</div>
        {/snippet}
        {#if tree}<Renderer node={tree} renderRegion={region} {registerGroup} />{/if}
    </div>
</section>
