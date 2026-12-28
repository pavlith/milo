<script lang="ts">
    import ActivityBar from '../../../desktop/components/left-sidebar.svelte';
    import { Check } from '@lucide/svelte';
    import ActivityBarItem from './ActivityBarItem.svelte';
    import * as Context from '@milo-platform/ui/context-menu';
    import type { WorkbenchState } from '../state.svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    const bar = $derived(bench.activity);
</script>

<ActivityBar>
    <Context.ContextMenu>
        <Context.ContextMenuTrigger class="block border-r border-border">
            <nav class="flex h-full flex-col items-center gap-2 p-2">
                {#each bar.getAll() as item (item.id)}
                    <ActivityBarItem {item} {bench} />
                {/each}
            </nav>
        </Context.ContextMenuTrigger>
        <Context.ContextMenuContent>
            {#each bar.items as item (item.id)}
                <Context.ContextMenuItem
                    onSelect={() => bench.activity.toggleContextMenuChecked(item.id)}
                >
                    {#if !bar.hidden.has(item.id)}<Check size={14} />{/if}{item.title}
                </Context.ContextMenuItem>
            {/each}
            {#each bar.context.values() as action}
                <Context.ContextMenuItem
                    disabled={action.disabled}
                    onSelect={() => bench.commands.run(action)}
                >
                    {action.title}
                </Context.ContextMenuItem>
            {/each}
            <Context.ContextMenuSeparator />
            <Context.ContextMenuItem onSelect={() => (bench.prefs.activity = false)}>
                {bench.prefs.t('menu.hideActivityBar')}
            </Context.ContextMenuItem>
        </Context.ContextMenuContent>
    </Context.ContextMenu>
</ActivityBar>
