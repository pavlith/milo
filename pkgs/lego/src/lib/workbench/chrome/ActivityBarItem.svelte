<script lang="ts">
    import Icon from '../../icons/Icon.svelte';
    import { Files, Search } from '@lucide/svelte';
    import { Button } from '../../components/ui/button';
    import type { Activity } from '../activity.svelte';
    import type { WorkbenchState } from '../state.svelte';
    let { bench, item }: { bench: WorkbenchState; item: Activity } = $props();
</script>

<Button
    size="icon"
    variant="ghost"
    title={item.title}
    aria-label={item.title}
    aria-pressed={bench.view === item.id}
    onclick={() => bench.controllers.activityBar.onClick(item.id)}
>
    {#if typeof item.icon === 'string'}<Icon icon={item.icon} size={20} />{:else if item.icon}<item.icon
            class="size-5"
        />
    {:else if item.id === 'Explorer'}<Files class="size-5" />
    {:else if item.id === 'Search'}<Search class="size-5" />
    {:else}{item.title.slice(0, 2)}{/if}
</Button>
