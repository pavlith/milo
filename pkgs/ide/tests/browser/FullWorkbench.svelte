<script lang="ts">
    import { onDestroy, untrack } from 'svelte';
    import RetainedView from './RetainedView.svelte';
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
    const loadPanel = async () => ({ default: RetainedView });
    bench.runtime.contributions.activate('fixture', (add) => {
        add('activity', { id: 'fixture.activity', title: 'Direct' }, {});
        add(
            'view',
            {
                id: 'fixture.view',
                title: 'Direct view',
                kind: 'custom',
                region: 'primary',
                activity: 'fixture.activity',
                movable: true,
            },
            { component: RetainedView }
        );
        add(
            'activity',
            {
                id: 'fixture.secondaryActivity',
                title: 'Direct secondary',
                secondaryView: 'fixture.secondary',
                placement: 'footer',
            },
            {}
        );
        add(
            'view',
            { id: 'fixture.secondary', title: 'Direct secondary', kind: 'custom', region: 'secondary' },
            { load: async () => ({ default: RetainedView }) }
        );
        add(
            'action',
            { id: 'fixture.navigate', title: 'Direct navigation' },
            { run: () => bench.showPanel('fixture.panel') }
        );
        add(
            'view',
            {
                id: 'fixture.navigation',
                title: 'Direct navigation',
                kind: 'navigation',
                activity: 'fixture.activity',
                action: { id: 'fixture.navigate' },
            },
            {}
        );
        add(
            'panel',
            { id: 'fixture.panel', title: 'Direct panel', toolbar: true },
            { load: loadPanel }
        );
        add(
            'panel',
            { id: 'fixture.idle', title: 'Idle panel', retention: 'recreatable' },
            { component: RetainedView, canEvict: () => true, prepareEviction: async () => true }
        );
        add('statusItem', { id: 'fixture.status', title: 'Direct status' }, { component: RetainedView });
    });
    bench.api.sidebar.add({ id: 'Extension', title: 'Extension before', component: RetainedView });
    let mounted = $state(true);
</script>

<section aria-label={name + ' fixture'}>
    <button onclick={() => bench.layout.toggleFocusMode()}>Full focus</button>
    <button onclick={() => bench.layout.toggleZenMode()}>Full Zen</button>
    <button onclick={() => (bench.palette = true)}>Full commands</button>
    <button
        onclick={() =>
            bench.api.sidebar.update({
                id: 'Extension',
                title: 'Extension after',
                component: RetainedView,
            })}
    >
        Update view
    </button>
    <button onclick={() => bench.runtime.contributions.update('fixture', 'panel',
        { id: 'fixture.panel', title: 'Updated panel', order: -10, toolbar: true },
        { load: loadPanel })}>Update panel</button>
    <button onclick={() => bench.showPanel('fixture.panel')}>Show panel</button>
    <button onclick={() => bench.api.panel.add({ id: 'OtherPanel', title: 'Other panel', component: RetainedView })}>Add other panel</button>
    <button onclick={() => bench.runtime.contributions.removeOwner('fixture')}>
        Dispose direct owner
    </button>
    <button onclick={() => (mounted = false)}>Unmount full workbench</button>
    {#if mounted}<div style="height: 450px"><Workbench {bench} /></div>{/if}
</section>
