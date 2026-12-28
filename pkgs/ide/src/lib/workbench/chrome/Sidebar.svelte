<script lang="ts">
    import SidebarPart from '../../../desktop/components/sidebar-part.svelte';
    import type { WorkbenchState } from '../state.svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    const bar = $derived(bench.activity);
    const activity = $derived(bar.runtimeItems.find((item) => bar.id(item) === bench.view));
    const views = $derived(activity ? (bar.sidebars.primary.get(activity.id) ?? []) : []);
</script>

{#if activity}
    <SidebarPart
        container={{
            id: activity.id,
            location: 'primary',
            title: activity.title,
            owner: activity.owner,
            actions: activity.actions,
            views,
        }}
        open={!!bench.view && bench.layout.mode === 'normal'}
        state={bar.viewState}
        moves={bar.sidebars.moves}
        updateState={bar.updateState}
        relocate={bar.relocate}
        activeTab={bar.activeTab}
    />
{/if}
