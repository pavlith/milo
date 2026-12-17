<script lang="ts">
    import { Check } from '@lucide/svelte';
    import ActivityBarItem from './ActivityBarItem.svelte';
    import * as Context from '../../components/ui/context-menu';
    import type { WorkbenchState } from '../state.svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    const bar = $derived(bench.activity);
</script>

<Context.Root>
    <Context.Trigger class="block border-r border-border">
        <nav class="flex h-full flex-col items-center gap-2 p-2">
            {#each bar.getAll() as item (item.id)}
                <ActivityBarItem {item} {bench} />
            {/each}
        </nav>
    </Context.Trigger>
    <Context.Content>
        {#each bar.items as item (item.id)}
            <Context.Item onSelect={() => bench.controllers.activityBar.onContextMenuClick(item.id)}>
                {#if !bar.hidden.has(item.id)}<Check size={14} />{/if}{item.title}
            </Context.Item>
        {/each}
        {#each bar.context.values() as action}
            <Context.Item disabled={action.disabled} onSelect={() => bench.commands.run(action)}>
                {action.title}
            </Context.Item>
        {/each}
        <Context.Separator />
        <Context.Item onSelect={() => (bench.prefs.activity = false)}>
            {bench.prefs.t('menu.hideActivityBar')}
        </Context.Item>
    </Context.Content>
</Context.Root>
