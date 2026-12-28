<script lang="ts">
    import ActivityBar from '../../../desktop/components/left-sidebar.svelte';
    import * as Tooltip from '@milo-platform/ui/tooltip';
    import { Check } from '@lucide/svelte';
    import * as Context from '@milo-platform/ui/context-menu';
    import type { WorkbenchState } from '../state.svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    const bar = $derived(bench.activity);
</script>

<Tooltip.Provider>
    <Context.ContextMenu>
        <Context.ContextMenuTrigger class="contents">
            <ActivityBar
                activities={bar.visibleItems}
                sidebarId={location => bench.runtime.manager.instanceId + '-' + location}
                isSelected={bar.isSelected}
                locationFor={bar.locationFor}
                isOpen={(location) => bench.layout.mode === 'normal' && (location === 'primary' ? !!bench.view : !!bench.auxiliary)}
                select={bar.select}
            />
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
</Tooltip.Provider>
