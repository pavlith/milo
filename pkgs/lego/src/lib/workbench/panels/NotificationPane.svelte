<script lang="ts">
    import { Button } from '../../components/ui/button';
    import { X } from '@lucide/svelte';
    import type { WorkbenchState } from '../state.svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    const t = (key: string) => bench.prefs.t(key);
</script>

{#each bench.notifications.items as notice (notice.id)}
    <div class="flex items-center justify-between gap-2">
        <p>{notice.value}</p>
        <Button
            size="icon-xs"
            variant="ghost"
            aria-label={t('editor.close')}
            onclick={() => bench.controllers.notification.onCloseNotification(notice.id)}
        >
            <X />
        </Button>
    </div>
{:else}{t('notification.title.no')}{/each}
