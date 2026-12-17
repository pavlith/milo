<script lang="ts">
    import type { WorkbenchState } from '../state.svelte';
    import { Button } from '../../components/ui/button';
    import Settings from '../../settings/Settings.svelte';
    import { X } from '@lucide/svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    let prefs = $derived(bench.prefs);
</script>

<aside class="h-full space-y-4 overflow-auto bg-[var(--ide-side)] p-3">
    <div class="flex items-center justify-between">
        <select aria-label="View" bind:value={bench.auxiliary}>
            <option value="Settings">{prefs.t('menu.settings')}</option>
            {#each bench.extensions.area('auxiliary') as item}<option value={item.id}>
                    {item.title}
                </option>{/each}
        </select>
        <Button
            size="icon-xs"
            variant="ghost"
            aria-label="Close settings"
            onclick={() => bench.controllers.auxiliary.onClick(null)}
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
        background: var(--color-muted);
        border-radius: 4px;
    }
</style>
