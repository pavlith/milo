<script lang="ts">
    import Activity from "@lucide/svelte/icons/activity";
    import FileText from "@lucide/svelte/icons/file-text";
    import { actionIDs, workbenchOwner } from "@milo-platform/workbench/actions/ids";
    import { useSystemState } from "$lib/modules/system-state";
    import { t } from "$lib/i18n";
    import ListItem from "@milo-platform/workbench/mobile/components/list-item.svelte";
    import Section from "@milo-platform/workbench/mobile/components/section.svelte";
    import State from "@milo-platform/workbench/mobile/components/state.svelte";
    import { getMobileContext } from "../context";
    import { notificationsId, tasksId } from "../system";

    const {
        choices,
        diagnostics,
        openResource,
        runtime: { actions, contributions, lifetime },
    } = getMobileContext();
    const { notifications, tasks } = useSystemState();
    const { mobileDestinations } = contributions;
    const unread = $derived(
        $notifications.status === "ready"
            ? ($notifications.value.items ?? []).filter(({ read }) => !read).length
            : undefined
    );
    const active = $derived($tasks.status === "ready" ? ($tasks.value.active ?? []).length : undefined);
    const systemLinks = $derived([
        {
            id: notificationsId,
            action: actionIDs.notifications,
            description: unread === undefined ? undefined : $t("mobile.notify.unreadCount", unread),
        },
        {
            id: tasksId,
            action: actionIDs.tasks,
            description: active === undefined ? undefined : $t("mobile.task.activeCount", active),
        },
    ]);
    const status = $derived($diagnostics.connection.status);
</script>

<section class="mobile-panel overflow-hidden" aria-labelledby="mobile-home-heading">
    <div class="grid gap-1 px-4 py-5">
        <h2 id="mobile-home-heading" class="text-(length:--mobile-heading) leading-tight font-semibold">
            {$t("mobile.workbench")}
        </h2>
    </div>
    <div class="flex items-center gap-3 border-t px-4 py-3" role="status">
        <Activity class="text-primary size-5 shrink-0" aria-hidden="true" />
        <span class="min-w-0 flex-1 font-medium">{$t("mobile.diagnostics.runtime")}</span>
        <span class="text-muted-foreground text-end text-xs" data-runtime-status={status}>
            {$t("mobile.runtime." + status)}
        </span>
    </div>
</section>

<Section title={$t("mobile.system.title")}>
    {#each systemLinks as link (link.id)}
        {@const destination = $mobileDestinations.find(({ id }) => id === link.id)}
        {#if destination}
            <ListItem
                title={$t(destination.title)}
                icon={destination.icon}
                description={link.description}
                navigates
                onclick={() => void actions.invoke({ id: link.action }, workbenchOwner, { signal: lifetime.signal })}
            />
        {/if}
    {/each}
</Section>

{#if $choices.length}
    <Section title={$t("mobile.resources")}>
        {#each $choices as choice (choice.id)}
            <ListItem
                title={$t(choice.title)}
                icon={choice.icon ?? FileText}
                navigates
                onclick={() => void openResource(choice.id)}
            />
        {/each}
    </Section>
{:else}
    <State state="empty" message={$t("mobile.resources.empty")} />
{/if}
