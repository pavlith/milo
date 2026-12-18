<script lang="ts">
    import type { WorkbenchState } from '../state.svelte';
    import { Button } from '@milo-platform/ui/button';
    import Settings from '../../settings/Settings.svelte';
    import { X } from '@lucide/svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    let prefs = $derived(bench.prefs);
</script>

<aside class="h-full space-y-4 overflow-auto bg-[var(--workbench-sidebar)] p-3">
    <div class="flex items-center justify-between">
        <select aria-label={prefs.t('sidebar.view')} bind:value={bench.auxiliary}>
            <option value="Settings">{prefs.t('menu.settings')}</option>
            {#each bench.extensions.area('auxiliary') as item}<option value={item.id}>
                    {item.title}
                </option>{/each}
        </select>
        <Button
            size="icon-xs"
            variant="ghost"
            aria-label={prefs.t('sidebar.closeSettings')}
            onclick={() => (bench.auxiliary = null)}
        >
            <X />
        </Button>
    </div>
    {#if bench.auxiliary === 'Settings'}
        <Settings {bench} />
    {:else if bench.auxiliary}
        {@const view = bench.extensions.views.get(bench.auxiliary)}
        {#if view}<view.component {bench} />{/if}
    {/if}
</aside>

<style>
    select {
        display: block;
        width: 100%;
        padding: 5px;
        background: var(--muted);
        border-radius: 4px;
    }
</style>
