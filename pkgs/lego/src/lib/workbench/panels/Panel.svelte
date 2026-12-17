<script lang="ts">
    import NotificationPane from './NotificationPane.svelte';
    import Output from './Output.svelte';
    import Problems from './Problems.svelte';
    import { Button } from '../../components/ui/button';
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

<div class="h-full overflow-auto">
    <div class="sticky top-0 flex items-center gap-1 overflow-auto bg-[var(--ide-side)] p-1">
        {#each tabs as tab}
            <Button
                variant="ghost"
                size="sm"
                aria-pressed={bench.panelTab === tab.id}
                onclick={() => bench.controllers.panel.onTabChange(tab.id)}
            >
                {tab.title}
            </Button>
        {/each}
        <div class="flex-1"></div>
        {#if bench.panelTab === 'Notifications' || bench.panelTab === 'Output'}
            <Button
                variant="ghost"
                size="icon-xs"
                aria-label={t('toolbar.clearAll')}
                onclick={() => bench.controllers.panel.onToolbarClick('clear')}
            >
                <Trash2 />
            </Button>
        {/if}
        <Button
            variant="ghost"
            size="icon-xs"
            aria-label={t(bench.maximized ? 'panel.toolbox.restoreSize' : 'panel.toolbox.maximize')}
            onclick={() => bench.molecule.panel.toggleMaximize()}
        >
            {#if bench.maximized}<Minimize2 />{:else}<Maximize2 />{/if}
        </Button>
        <Button
            variant="ghost"
            size="icon-xs"
            aria-label={t('panel.toolbox.closePanel')}
            onclick={() => bench.controllers.panel.onClose()}
        >
            <X />
        </Button>
    </div>
    <div class="space-y-1 px-3 py-2 font-mono">
        {#if bench.panelTab === 'Problems'}
            <Problems {bench} />
        {:else if bench.panelTab === 'Output'}
            <Output lines={bench.output} />
        {:else if bench.panelTab === 'Notifications'}
            <NotificationPane {bench} />
        {:else}
            {@const view = bench.extensions.views.get(bench.panelTab)}
            {#if view}<view.component {bench} />{/if}
        {/if}
    </div>
</div>
