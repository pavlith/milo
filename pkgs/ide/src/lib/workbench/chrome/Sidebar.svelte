<script lang="ts">
    import { untrack } from 'svelte';
    import { retainedActivities, visitedActivities } from '../../../desktop/components/sidebar-views';
    import SidebarPart from '../../../desktop/components/sidebar-part.svelte';
    import type { WorkbenchState } from '../state.svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    const bar = $derived(bench.activity);
    const activity = $derived(bar.runtimeItems.find((item) => bar.id(item) === bench.view));
    const sidebars = $derived(bar.sidebars);
    const available = $derived(bar.runtimeItems.filter(entry => sidebars.primary.has(entry.id)));
    let visited = $state.raw<ReadonlySet<string>>(new Set());
    $effect(() => {
        visited = visitedActivities(untrack(() => visited), available, activity);
    });
    const containers = $derived(retainedActivities(visited, available));
</script>

<div id={bench.runtime.manager.instanceId + "-primary"} class="h-full min-h-0 overflow-hidden bg-sidebar">
    {#each containers as entry (entry.id)}
        {@const open = activity?.id === entry.id && bench.layout.mode === 'normal'}
        <div class="h-full min-h-0 overflow-hidden bg-sidebar" style:display={open ? undefined : 'none'}
            inert={!open} aria-hidden={!open}>
            <SidebarPart
                container={{
                    id: entry.id,
                    location: 'primary',
                    title: entry.title,
                    owner: entry.owner,
                    actions: entry.actions,
                    views: sidebars.primary.get(entry.id) ?? [],
                }}
                {open}
                state={bar.viewState}
                moves={sidebars.moves}
                updateState={bar.updateState}
                relocate={bar.relocate}
                activeTab={bar.activeTab}
            />
        </div>
    {/each}
</div>
