<script lang="ts">
    import BottomPanel from '../../../desktop/components/panel.svelte';
    import NotificationPane from './NotificationPane.svelte';
    import Output from './Output.svelte';
    import Problems from './Problems.svelte';
    import ShellAction from '../../../shared/components/shell-action.svelte';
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
    const aliases = $derived(new Map($panels.map(entry => [entry.id, bench.extensions.viewID(entry)])));
    const panelID = (id: string) => aliases.get(id) ?? id;
    const selected = $derived(tabs.find(tab => panelID(tab.id) === bench.panelTab));
    $effect(() => {
        if (!selected) {
            if (tabs.length) bench.panelTab = panelID(tabs[0].id);
            else bench.panel = false;
        }
    });
</script>

<BottomPanel
    panels={tabs}
    {selected}
    select={(id) => bench.showPanel(panelID(id))}
    open={bench.panel && bench.layout.mode === 'normal'}
    maximized={bench.maximized}
    maximize={() => bench.api.panel.toggleMaximize()}
    close={() => bench.api.panel.close()}
>
    {#snippet extraActions()}
        {#if bench.panelTab === 'Notifications' || bench.panelTab === 'Output'}
            <ShellAction
                label={t('toolbar.clearAll')}
                onclick={() => bench.api.panel.runToolbarAction('clear')}
            >
                <Trash2 />
            </ShellAction>
        {/if}
    {/snippet}
    {#snippet renderContent(tab, visible, toolbar)}
        {#if 'owner' in tab}
            <ContributionContent entry={tab} props={{ visible, toolbar }} />
        {:else}
            <div class="space-y-1 px-3 py-2 font-mono">
                {#if tab.id === 'Problems'}
                    <Problems {bench} {visible} />
                {:else if tab.id === 'Output'}
                    <Output lines={visible ? bench.output : []} />
                {:else if tab.id === 'Notifications'}
                    <NotificationPane {bench} />
                {/if}
            </div>
        {/if}
    {/snippet}
</BottomPanel>
