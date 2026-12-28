<script lang="ts">
    import StatusBar from '../../../desktop/components/status-bar.svelte';
    import { Bell, TriangleAlert } from '@lucide/svelte';
    import type { WorkbenchState } from '../state.svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    import ContributionContent from '../../../shared/components/contribution-content.svelte';
    const items = $derived(bench.runtime.contributions.statusItems);
    const t = (key: string) => bench.prefs.t(key);
</script>

{#snippet entries(side: 'left' | 'right')}
    {#each $items.filter((item) => (item.align === 'end' ? 'right' : 'left') === side) as item (item.id)}
        <span
            onclick={() => bench.events.emit('status', bench.extensions.viewID(item))}
            role="presentation"
        >
            <ContributionContent entry={item} props={{}} />
        </span>
    {/each}
{/snippet}
<StatusBar>
    {#if bench.builtin.enabled('builtInStatusProblems') && bench.builtin.enabled('builtInPanelProblems')}
        <button
            class="flex items-center gap-1"
            aria-label={t('panel.problems.title')}
            onclick={() => bench.api.problems.toggleProblems()}
        >
            <TriangleAlert size={14} />{bench.problems.length}
        </button>
    {/if}
    <span>{t('status.files').replace('{0}', String(bench.files.length))}</span>
    {@render entries('left')}
    <span class="flex-1"></span>
    {@render entries('right')}
    <span>{bench.current.position}</span><span>{bench.active?.language ?? ''}</span>
    {#if bench.builtin.enabled('builtInNotification')}
        <button
            class="flex items-center gap-1"
            aria-label={t('notification.title')}
            onclick={() => bench.notifications.toggleNotification()}
        >
            <Bell size={14} />{bench.notifications.unread}
        </button>
    {/if}
</StatusBar>
