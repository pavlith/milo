<script lang="ts">
    import SidebarPart from '../../../desktop/components/sidebar-part.svelte';
    import type { WorkbenchState } from '../state.svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    const bar = $derived(bench.activity);
    const views = $derived(bar.sidebars.secondary);
    const selected = $derived(views.find((view) => bench.extensions.viewID(view) === bench.auxiliary));
</script>

<SidebarPart
    container={{ id: 'ide.file.secondary', location: 'secondary', title: 'workbench.secondary', views }}
    visibleViews={selected ? [selected] : []}
    switchView={(id) => bar.selectSecondary(id)}
    close={() => (bench.auxiliary = null)}
    open={!!bench.auxiliary && bench.layout.mode === 'normal'}
    state={bar.viewState}
    moves={bar.sidebars.moves}
    updateState={bar.updateState}
    relocate={bar.relocate}
/>
