<script lang="ts">
    import { Bell, TriangleAlert } from '@lucide/svelte';
    import type { WorkbenchState } from '../state.svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    import StatusItem from './StatusItem.svelte';
    const t = (key: string) => bench.prefs.t(key);
</script>

{#snippet entries(side: 'left' | 'right')}
    {#each bench.extensions
        .area('status')
        .filter((view) => (view.align ?? 'left') === side) as view (view.id)}
        <StatusItem {bench} {view} />
    {/each}
{/snippet}
<footer
    class="flex shrink-0 items-center gap-4 border-t border-border px-4 py-1 text-xs text-[color:var(--muted-foreground)]"
>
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
</footer>
