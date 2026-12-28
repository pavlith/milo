<script lang="ts">
    import { onDestroy } from 'svelte';
    import { writable } from 'svelte/store';
    import { WorkbenchShell, ContributionLayout, provideWorkbenchPresentation } from '../../src/desktop';
    import { provideActions } from '../../src/runtime/actions/context';
    import { createWorkbenchRuntime } from '../../src/runtime/shared/runtime';
    import { createMemoryStorage } from '../../src/runtime/model/platform';
    import type { Translate } from '../../src/runtime/model/text';
    import RetainedView from './RetainedView.svelte';

    const runtime = createWorkbenchRuntime({
        context: () => ({ layer: 'workbench', flags: ['workbench'] }),
        report() {},
    });
    const { contributions, manager } = runtime;
    const { views, activities } = contributions;
    const preferences = createMemoryStorage();
    let root = $state<HTMLElement>(undefined!);
    provideActions(runtime.actions);
    provideWorkbenchPresentation({
        translate: writable<Translate>((text) => (typeof text === 'string' ? text : text.en)),
        preferences,
        root: () => root,
    });
    contributions.activate('test', (add) => {
        add('activity', { id: 'test.files', title: 'Files' }, {});
        add(
            'view',
            {
                id: 'test.primary',
                title: 'Navigation',
                kind: 'custom',
                region: 'primary',
                activity: 'test.files',
            },
            { component: RetainedView }
        );
        add(
            'view',
            { id: 'test.secondary', title: 'Inspector', kind: 'custom', region: 'secondary' },
            { component: RetainedView }
        );
    });
    onDestroy(() => {
        void runtime.lifetime.dispose();
    });
    let mounted = $state(true);
    let layout = $state<ReturnType<typeof ContributionLayout>>();
    let workspace = $state.raw(manager.state);
    const stop = manager.subscribe((value) => (workspace = value));
    onDestroy(stop);
</script>

<section aria-label="Contribution fixture">
    <button onclick={() => layout?.toggle('primary')}>Contribution primary</button>
    <button onclick={() => layout?.toggle('panel')}>Contribution panel</button>
    <button onclick={() => layout?.toggleFocusMode()}>Contribution focus</button>
    <button onclick={() => layout?.togglePanelMaximized()}>Contribution maximize</button>
    <button onclick={() => (mounted = !mounted)}>Contribution remount</button>
    <div style="height: 400px">
        <WorkbenchShell bind:element={root} aria-label="Contribution workbench">
            {#snippet children()}
                {#if mounted}
                    <ContributionLayout
                        bind:this={layout}
                        activities={$activities}
                        views={$views}
                        {manager}
                        editor={workspace}
                        choices={[]}
                    >
                        {#snippet panel()}<RetainedView />{/snippet}
                    </ContributionLayout>
                {/if}
            {/snippet}
        </WorkbenchShell>
    </div>
</section>
