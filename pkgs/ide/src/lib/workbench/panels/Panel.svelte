<script lang="ts">
    import BottomPanel from '../../../desktop/components/panel.svelte';
    import NotificationPane from './NotificationPane.svelte';
    import Output from './Output.svelte';
    import Problems from './Problems.svelte';
    import { Button } from '@milo-platform/ui/button';
    import { Trash2 } from '@lucide/svelte';
    import ContributionContent from '../../../shared/components/contribution-content.svelte';
    import type { WorkbenchState } from '../state.svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    const t = (key: string) => bench.prefs.t(key);
    const panels = $derived(bench.runtime.contributions.panels);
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
        ...$panels,
    ]);
    function panelID(id: string) {
        const entry = $panels.find(entry => entry.id === id);
        return entry ? bench.extensions.viewID(entry) : id;
    }
    $effect(() => {
        if (!tabs.some((item) => panelID(item.id) === bench.panelTab)) {
            if (tabs.length) bench.panelTab = panelID(tabs[0].id);
            else bench.panel = false;
        }
    });
</script>

<BottomPanel
    panels={tabs}
    selected={tabs.find((tab) => panelID(tab.id) === bench.panelTab)}
    select={(id) => bench.showPanel(panelID(id))}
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
    {#snippet renderContent(tab, visible, toolbar)}
        {@const view = $panels.find(entry => entry.id === tab.id)}
        {#if view}
            <ContributionContent entry={view} props={{ visible, toolbar }} />
        {:else}
            <div class="space-y-1 px-3 py-2 font-mono">
                {#if tab.id === 'Problems'}
                    <Problems {bench} />
                {:else if tab.id === 'Output'}
                    <Output lines={bench.output} />
                {:else if tab.id === 'Notifications'}
                    <NotificationPane {bench} />
                {/if}
            </div>
        {/if}
    {/snippet}
</BottomPanel>
