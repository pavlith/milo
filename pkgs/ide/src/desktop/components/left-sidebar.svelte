<script lang="ts">
    import { onDestroy, type Snippet } from 'svelte';
    import type { SidebarLocation } from './sidebar-views.ts';
    import type { Activity } from '@pavlith/ide/runtime/contributions';
    import * as Sidebar from '@milo-platform/ui/sidebar';
    import { useActions } from '@pavlith/ide/runtime/actions/context';
    import { useWorkbenchPresentation } from '@pavlith/ide/presentation/context';
    const { translate: t } = useWorkbenchPresentation();
    import { LayoutGrid } from '@lucide/svelte';

    let {
        activities = [],
        sidebarId,
        children,
        isSelected = () => false,
        locationFor = () => undefined,
        isOpen = () => false,
        select = () => {},
    }: {
        activities?: readonly Activity[];
        sidebarId?: (location: SidebarLocation) => string;
        children?: Snippet;
        isSelected?: (activity: Activity) => boolean;
        locationFor?: (activity: Activity) => SidebarLocation | undefined;
        isOpen?: (location: SidebarLocation) => boolean;
        select?: (activity: Activity) => void;
    } = $props();
    let warmup: AbortController | undefined;
    function cancelWarmup() {
        warmup?.abort();
        warmup = undefined;
    }
    function warm(activity: Activity) {
        cancelWarmup();
        if (!activity.preload || isSelected(activity)) return;
        warmup = new AbortController();
        activity.preload(warmup.signal);
    }
    onDestroy(cancelWarmup);
    const actions = useActions();
    const actionDisabled = (action: NonNullable<Activity['action']>, owner: string) => {
        $actions;
        return actions.status(action, owner) !== 'enabled';
    };
    const buttonClass = 'relative h-8 justify-center p-0';
    const activityButtonClass = `${buttonClass} aria-[current=true]:before:bg-primary aria-[current=true]:before:absolute aria-[current=true]:before:inset-y-2 aria-[current=true]:before:start-0 aria-[current=true]:before:w-0.5 aria-[current=true]:before:rounded-full`;
</script>

{#snippet activityButton(activity: Activity)}
    {@const Icon = activity.icon ?? LayoutGrid}
    {@const label = $t(activity.title)}
    {@const selected = isSelected(activity)}
    {@const ref = activity.action}
    {@const location = ref ? undefined : locationFor(activity)}
    {@const open = !!location && selected && isOpen(location)}
    <Sidebar.MenuItem onpointerenter={() => warm(activity)} onpointerleave={cancelWarmup}>
        <Sidebar.MenuButton
            class={ref ? buttonClass : activityButtonClass}
            isActive={open}
            aria-current={selected ? 'true' : undefined}
            aria-expanded={location ? open : undefined}
            aria-controls={location && sidebarId?.(location)}
            aria-haspopup={ref ? 'dialog' : undefined}
            aria-label={label}
            tooltipContent={label}
            disabled={ref && actionDisabled(ref, activity.owner)}
            onfocus={(event) => {
                if (event.currentTarget.matches(':focus-visible')) warm(activity);
            }}
            onblur={cancelWarmup}
            onclick={() => {
                cancelWarmup();
                select(activity);
            }}
        >
            <Icon class="size-activity-icon" aria-hidden="true" />
        </Sidebar.MenuButton>
    </Sidebar.MenuItem>
{/snippet}

{#snippet activityList(footer: boolean)}
    <Sidebar.Menu class="gap-1">
        {#each activities.filter(({ placement }) => (placement === 'footer') === footer) as activity (activity.id)}
            {@render activityButton(activity)}
        {/each}
    </Sidebar.Menu>
{/snippet}

<Sidebar.Root data-region="left" class="w-activity-bar shrink-0 border-e">
    {#if children}{@render children()}{:else}
        <Sidebar.Content>
            <Sidebar.Group class="px-1.5 py-2" role="navigation" aria-label={$t('workbench.left')}>
                <Sidebar.GroupContent>
                    {@render activityList(false)}
                </Sidebar.GroupContent>
            </Sidebar.Group>
        </Sidebar.Content>
        <Sidebar.Footer class="shrink-0 px-1.5 py-2">
            {@render activityList(true)}
        </Sidebar.Footer>
    {/if}
</Sidebar.Root>
