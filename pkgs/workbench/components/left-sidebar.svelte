<script lang="ts">
    import type { Activity } from "@milo-platform/workbench/contributions";
    import * as Sidebar from "@milo-platform/ui/sidebar";
    import { useActions } from "@milo-platform/workbench/actions/context";
    import { useWorkbenchPresentation } from "@milo-platform/workbench/components/context";
    const { translate: t } = useWorkbenchPresentation();
    import { LayoutGrid } from "@lucide/svelte";

    let {
        activities,
        activeId,
        primaryOpen,
        hasViews,
        select,
    }: {
        activities: readonly Activity[];
        activeId?: string;
        primaryOpen: boolean;
        hasViews: (id: string) => boolean;
        select: (activity: Activity) => void;
    } = $props();
    const actions = useActions();
    const actionDisabled = (action: NonNullable<Activity["action"]>, owner: string) => {
        $actions;
        return actions.status(action, owner) !== "enabled";
    };
    const buttonClass = "relative h-8 justify-center p-0";
    const activityButtonClass = `${buttonClass} aria-[current=true]:before:bg-primary aria-[current=true]:before:absolute aria-[current=true]:before:inset-y-2 aria-[current=true]:before:start-0 aria-[current=true]:before:w-0.5 aria-[current=true]:before:rounded-full`;
</script>

{#snippet activityButton(activity: Activity)}
    {@const Icon = activity.icon ?? LayoutGrid}
    {@const label = $t(activity.title)}
    {@const selected = activeId === activity.id}
    {@const ref = activity.action}
    {@const controlsView = !ref && hasViews(activity.id)}
    <Sidebar.MenuItem>
        <Sidebar.MenuButton
            class={ref ? buttonClass : activityButtonClass}
            isActive={selected && primaryOpen}
            aria-current={selected ? "true" : undefined}
            aria-expanded={controlsView ? selected && primaryOpen : undefined}
            aria-controls={controlsView ? "primary" : undefined}
            aria-haspopup={ref ? "dialog" : undefined}
            aria-label={label}
            tooltipContent={label}
            disabled={ref && actionDisabled(ref, activity.owner)}
            onclick={() => select(activity)}
        >
            <Icon class="size-activity-icon" />
        </Sidebar.MenuButton>
    </Sidebar.MenuItem>
{/snippet}

<Sidebar.Root data-region="left" class="w-activity-bar shrink-0 border-e">
    <Sidebar.Content>
        <Sidebar.Group class="px-1.5 py-2" role="navigation" aria-label={$t("workbench.left")}>
            <Sidebar.GroupContent>
                <Sidebar.Menu class="gap-1">
                    {#each activities.filter(({ placement }) => placement !== "footer") as activity (activity.id)}
                        {@render activityButton(activity)}
                    {/each}
                </Sidebar.Menu>
            </Sidebar.GroupContent>
        </Sidebar.Group>
    </Sidebar.Content>
    <Sidebar.Footer class="shrink-0 px-1.5 py-2">
        <Sidebar.Menu class="gap-1">
            {#each activities.filter(({ placement }) => placement === "footer") as activity (activity.id)}
                {@render activityButton(activity)}
            {/each}
        </Sidebar.Menu>
    </Sidebar.Footer>
</Sidebar.Root>
