<script lang="ts">
    import { Segmented } from "@milo-platform/ui/segmented";
    import { Switch } from "@milo-platform/ui/switch";
    import { buttonVariants } from "@milo-platform/ui/button";
    import { PanelAction, PanelFeedback, PanelFilter, PanelToolbar } from "@milo-platform/ui/panel";
    import * as Popover from "@milo-platform/ui/popover";
    import { Toaster } from "@milo-platform/ui/sonner";
    import { ListView } from "@milo-platform/view/list";
    import { useActions } from "@milo-platform/workbench/actions/context";
    import { actionIDs } from "@milo-platform/workbench/actions/ids";
    import { titleOf } from "@milo-platform/workbench/actions/registry";
    import { dateTime, t } from "$lib/i18n";
    import { Bell, Check, CheckCheck, CircleAlert, CircleCheck, Info, Trash2, TriangleAlert, X } from "@lucide/svelte";
    import { onDestroy } from "svelte";
    import { SvelteSet } from "svelte/reactivity";
    import { runGuarded } from "../operation-guard";
    import { filterNotifications, notificationContent, notificationSeverities } from "./inbox";
    import { actionReference } from "../command-backend";
    import { usePlatform } from "$lib/platform/context";
    import { preference, toastsID } from "../settings/state";
    import { notificationCenterOpen } from "./desktop";
    import { useSystemState } from "../system-state";

    const actions = useActions();
    const { notifications, notificationAPI, notificationSources, openNotificationAction, settings, settingPending, updateSetting } = useSystemState();
    onDestroy(() => {
        notificationCenterOpen.set(false);
    });
    let failed = $state(false);
    let items = $derived($notifications.status === "ready" ? ($notifications.value.items ?? []) : []);
    type ReadFilter = "all" | "unread";
    let readFilter = $state<ReadFilter>("all");
    let readFilters = $derived<{ value: ReadFilter; label: string }[]>([
        { value: "all", label: $t("notify.all") },
        { value: "unread", label: $t("notify.new") },
    ]);
    let severity = $state("");
    let visibleItems = $derived(filterNotifications(items, readFilter === "unread", severity));
    let toasts = $derived(preference($settings, toastsID));
    const pending = new SvelteSet<string>();
    const bulkKey = "";
    let unread = $derived(items.reduce((count, item) => count + Number(!item.read), 0));
    let bellLabel = $derived(unread ? $t("notify.unread", unread) : $t("notify.title"));
    const { theme } = usePlatform();
    const icons = { info: Info, success: CircleCheck, warning: TriangleAlert, error: CircleAlert };

    const severityStyles = {
        info: "text-status-info",
        success: "text-status-success",
        warning: "text-status-warning",
        error: "text-status-error",
    };
    let timeLabel = $derived($dateTime({ dateStyle: "medium", timeStyle: "short" }));

    function lookup(id: string) {
        $actions;
        return actions.lookup(id);
    }

    async function change(run: () => PromiseLike<unknown> | undefined) {
        failed = false;
        try {
            await run();
        } catch {
            failed = true;
        }
    }
    function mutate(id: string, run: (api: Awaited<ReturnType<typeof notificationAPI>>) => PromiseLike<void>) {
        if (pending.has(bulkKey) || (id === bulkKey && pending.size)) return;
        return change(() => runGuarded(pending, [id], async () => run(await notificationAPI())));
    }
</script>

<Popover.Root
    bind:open={
        () => $notificationCenterOpen,
        (next) => {
            if (next) void actions.invoke({ id: actionIDs.notifications });
            else $notificationCenterOpen = false;
        }
    }
>
    <Popover.Trigger
        aria-label={bellLabel}
        title={bellLabel}
        class={buttonVariants({ variant: "ghost", size: "xs", class: "notification-trigger" })}
    >
        <Bell aria-hidden="true" class="size-toolbar-icon" />
        {#if unread}
            <span class="bg-selection text-selection-foreground rounded-sm px-1 leading-4 tabular-nums" aria-hidden="true">
                {unread > 99 ? "99+" : unread}
            </span>
        {/if}
    </Popover.Trigger>
    <Popover.Content
        side="top"
        align="end"
        class="notification-center gap-0 overflow-auto p-0"
        aria-label={$t("notify.title")}
    >
        <div class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b px-3 py-2">
            <Popover.Title class="font-semibold">{$t("notify.title")}</Popover.Title>
            <label for="notify-dnd" class="text-muted-foreground flex items-center gap-2 text-xs">
                <Switch
                    id="notify-dnd"
                    size="sm"
                    disabled={!toasts || settingPending(toasts.schema)}
                    bind:checked={
                        () => toasts?.value.enabled === false,
                        (checked) => {
                            const entry = toasts;
                            if (entry && entry.value.enabled !== !checked) {
                                void change(() =>
                                    updateSetting(entry.schema, (api) => api.Set(toastsID, { enabled: !checked }))
                                );
                            }
                        }
                    }
                />
                {$t("notify.dnd")}
            </label>
        </div>
        <div class="milo-panel-toolbar-surface shrink-0 text-xs">
            <PanelToolbar label={$t("notify.title")}>
                <Segmented options={readFilters} value={readFilter} label={$t("notify.statusFilter")} change={(value) => (readFilter = value)} />
                <PanelFilter label={$t("notify.severityFilter")} bind:value={severity}>
                    <option value="">{$t("notify.allSeverities")}</option>
                    {#each notificationSeverities as option (option)}
                        <option value={option}>{$t("notify.severity." + option)}</option>
                    {/each}
                </PanelFilter>
                {#snippet actions()}
                    <PanelAction
                        iconOnly
                        label={$t("notify.markAll")}
                        disabled={!unread || !!pending.size}
                        onclick={() => mutate(bulkKey, (api) => api.MarkAllRead())}
                    >
                        <CheckCheck aria-hidden="true" />
                    </PanelAction>
                    <PanelAction
                        iconOnly
                        label={$t("notify.clear")}
                        disabled={!items.length || !!pending.size}
                        onclick={() => mutate(bulkKey, (api) => api.Clear())}
                    >
                        <Trash2 aria-hidden="true" />
                    </PanelAction>
                {/snippet}
            </PanelToolbar>
        </div>
        <div class="inbox">
            {#if failed}<PanelFeedback kind="error" inset message={$t("notify.operationFailed")} />{/if}
            {#if $notifications.status === "loading"}
                <PanelFeedback kind="loading" inset message={$t("system.loading")} />
            {:else if $notifications.status === "error"}
                <PanelFeedback kind="error" inset message={$t($notifications.error)} />
            {:else if !visibleItems.length}
                <PanelFeedback kind="empty" inset message={$t(
                    !items.length ? "notify.empty" : readFilter === "unread" && !severity ? "notify.noUnread" : "notify.noMatches"
                )} />
            {:else}
                <ListView items={visibleItems} keyOf={(item) => item.id} class="divide-y">
                    {#snippet row(item)}
                        {@const content = notificationContent(item, $notificationSources)}
                        {@const Icon = icons[content.severity]}
                        <li class={["notification-row", !item.read && "bg-muted/60"]}>
                            <Icon aria-hidden="true" class={["mt-0.5 size-toolbar-icon", severityStyles[content.severity]]} />
                            <div class="min-w-0">
                                <p class="font-semibold wrap-anywhere">{$t(content.title)}</p>
                                {#if content.description}<p
                                        class="text-muted-foreground text-xs wrap-anywhere whitespace-pre-wrap"
                                    >
                                        {$t(content.description)}
                                    </p>{/if}
                                <div class="text-muted-foreground flex flex-wrap gap-x-2 pt-1 text-xs">
                                    <span class={severityStyles[content.severity]}>
                                        {$t("notify.severity." + content.severity)}
                                    </span>
                                    <span class="wrap-anywhere" title={item.owner}>{$t(content.source)}</span>
                                    <time datetime={item.time} class="tabular-nums">
                                        {timeLabel.format(new Date(item.time))}
                                    </time>
                                    {#if !item.read}<span class="font-medium">{$t("notify.new")}</span>{/if}
                                </div>
                                {#if item.actions?.length}
                                    <div class="flex flex-wrap gap-1 pt-1">
                                        {#each item.actions as wire}
                                            {@const ref = actionReference(wire)}
                                            {@const action = lookup(ref.id)}
                                            {@const disabled = !action || actions.status(ref, item.owner) !== "enabled"}
                                            <PanelAction
                                                label={action ? titleOf(action.title, $t) : $t("notify.actionUnavailable")}
                                                {disabled}
                                                title={disabled ? $t("notify.actionUnavailable") : undefined}
                                                onclick={() => {
                                                    $notificationCenterOpen = false;
                                                    void change(() => openNotificationAction(item, wire));
                                                }}
                                            />
                                        {/each}
                                    </div>
                                {/if}
                            </div>
                            <div class="flex gap-1">
                                <PanelAction
                                    iconOnly
                                    label={$t("notify.markRead")}
                                    disabled={item.read || pending.has(bulkKey) || pending.has(item.id)}
                                    aria-label={$t("notify.markReadNamed", $t(content.title))}
                                    onclick={() => mutate(item.id, (api) => api.MarkRead(item.id))}
                                >
                                    <Check aria-hidden="true" />
                                </PanelAction>
                                <PanelAction
                                    iconOnly
                                    label={$t("notify.dismiss")}
                                    disabled={pending.has(bulkKey) || pending.has(item.id)}
                                    aria-label={$t("notify.dismissNamed", $t(content.title))}
                                    onclick={() => mutate(item.id, (api) => api.Dismiss(item.id))}
                                >
                                    <X aria-hidden="true" />
                                </PanelAction>
                            </div>
                        </li>
                    {/snippet}
                </ListView>
            {/if}
        </div>
    </Popover.Content>
</Popover.Root>
<Toaster theme={$theme} closeButton position="bottom-right" />

<style>
    :global(.notification-trigger) {
        --milo-button-min: calc(var(--milo-workbench-status-bar) - 2 * var(--milo-space-1));
        --milo-button-size: var(--milo-button-min);
        padding: 0 var(--milo-space-3);
    }

    :global(.notification-center) {
        inline-size: min(27rem, calc(100vw - 1.5rem));
        max-block-size: min(34rem, var(--bits-popover-content-available-height, 80vh));
        font-size: var(--milo-font-size);
        line-height: var(--milo-leading-body);
    }

    .inbox { min-block-size: 0; overflow-y: auto; }

    .notification-row {
        display: grid;
        grid-template-columns: auto minmax(0, 1fr) auto;
        align-items: start;
        gap: var(--milo-space-4);
        padding: var(--milo-space-4) var(--milo-space-6);
    }

    .notification-row :global([data-slot="button"]) { white-space: normal; overflow-wrap: anywhere; }
</style>
