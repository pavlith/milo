<script lang="ts">
    import BottomPanel from '../../../desktop/components/panel.svelte';
    import NotificationPane from './NotificationPane.svelte';
    import Output from './Output.svelte';
    import Problems from './Problems.svelte';
    import { Button } from '@milo-platform/ui/button';
    import { Maximize2, Minimize2, X, Trash2 } from '@lucide/svelte';
    import type { WorkbenchState } from '../state.svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    const t = (key: string) => bench.prefs.t(key);
    let tabs = $derived([
        ...(bench.builtin.enabled('builtInOutputPanel')
            ? [{ id: 'Output', title: t('panel.output.title') }]
            : []),
        ...(bench.builtin.enabled('builtInPanelProblems')
            ? [{ id: 'Problems', title: t('panel.problems.title') }]
            : []),
        ...(bench.builtin.enabled('builtInNotification')
            ? [{ id: 'Notifications', title: t('notification.title') }]
            : []),
        ...bench.extensions.area('panel'),
    ]);
    $effect(() => {
        if (!tabs.some((item) => item.id === bench.panelTab)) {
            if (tabs.length) bench.panelTab = tabs[0].id;
            else bench.panel = false;
        }
    });
</script>

<BottomPanel
    panels={tabs}
    selected={tabs.find((tab) => tab.id === bench.panelTab)}
    select={(id) => bench.showPanel(id)}
    open={bench.panel}
    maximized={bench.maximized}
    maximize={() => bench.api.panel.toggleMaximize()}
    close={() => bench.api.panel.close()}
>
    {#snippet extraActions()}
        {#if bench.panelTab === 'Notifications' || bench.panelTab === 'Output'}
            <Button
                variant="ghost"
                size="icon-xs"
                aria-label={t('toolbar.clearAll')}
                onclick={() => bench.api.panel.runToolbarAction('clear')}
            >
                <Trash2 />
            </Button>
        {/if}
    {/snippet}
    {#snippet renderContent(tab)}
        <div class="space-y-1 px-3 py-2 font-mono">
            {#if tab.id === 'Problems'}
                <Problems {bench} />
            {:else if tab.id === 'Output'}
                <Output lines={bench.output} />
            {:else if tab.id === 'Notifications'}
                <NotificationPane {bench} />
            {:else}
                {@const view = bench.extensions.views.get(tab.id)}
                {#if view}<view.component {bench} />{/if}
            {/if}
        </div>
    {/snippet}
</BottomPanel>
