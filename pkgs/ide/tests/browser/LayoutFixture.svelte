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
    let saved = runtime.snapshot();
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
    <button onclick={() => (maximized = !maximized)}>Maximize panel</button>
    <output aria-label="Registered splits">{registered}</output>
    <button onclick={() => groups.get('workbench')?.setLayout([35, 65, 0])}>Resize sidebar</button>
    <button onclick={() => runtime.resize('primary-sidebar', { unit: 'percent', value: 12 })}>
        Narrow sidebar
    </button>
    <button onclick={() => runtime.restore(saved)}>Restore sizes</button>
    <button onclick={() => (saved = runtime.snapshot())}>Snapshot sizes</button>
    <output aria-label="Snapshot">{JSON.stringify(runtime.snapshot())}</output>
    <div style="width: 600px; height: 240px;">
        {#snippet region(id: string)}
            <div data-testid={id}>
                {id}{#if id === 'editor-group:1'}<input aria-label="Editor draft" />{/if}
            </div>
        {/snippet}
        {#if tree}<Renderer
                node={tree}
                renderRegion={region}
                {registerGroup}
                onSizes={(id, ids, sizes, extent) => {
                    if (!(maximized && id === 'main')) runtime.captureSizes(id, ids, sizes, extent);
                }}
            />{/if}
    </div>
</section>
