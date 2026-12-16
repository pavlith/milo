<script lang="ts">
    import { Select } from "@milo-platform/ui/select";
    import { Switch } from "@milo-platform/ui/switch";
    import { Button } from "@milo-platform/ui/button";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import * as Popover from "@milo-platform/ui/popover";
    import { Toaster } from "@milo-platform/ui/sonner";
    import { useActions } from "@milo-platform/workbench/actions/context";
    import { actionIDs } from "@milo-platform/workbench/actions/ids";
    import { titleOf } from "@milo-platform/workbench/actions/registry";
    import { dateTime, t } from "$lib/i18n";
    import { Bell, Check, CircleAlert, CircleCheck, Info, TriangleAlert, X } from "@lucide/svelte";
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
    let unreadOnly = $state(false);
    let severity = $state("");
    let visibleItems = $derived(filterNotifications(items, unreadOnly, severity));
    let toasts = $derived(preference($settings, toastsID));
    const pending = new SvelteSet<string>();
    const bulkKey = "";
    let unread = $derived(items.reduce((count, item) => count + Number(!item.read), 0));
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
        aria-label={unread ? $t("notify.unread", unread) : $t("notify.title")}
        title={unread ? $t("notify.unread", unread) : $t("notify.title")}
        class="ui-focus hover:bg-accent active:bg-pressed aria-expanded:bg-selection aria-expanded:text-selection-foreground flex h-5 items-center gap-1 rounded-sm px-1.5"
    >
        <Bell class="size-toolbar-icon" />
        {#if unread}<span
                class="bg-selection text-selection-foreground min-w-4 rounded-sm px-1 text-center text-[10px] leading-4 tabular-nums"
            >
                {unread > 99 ? "99+" : unread}
            </span>{/if}
    </Popover.Trigger>
    <Popover.Content
        side="top"
        align="end"
        class="w-[min(27rem,calc(100vw-1.5rem))] gap-0 p-0"
        aria-label={$t("notify.title")}
    >
        <div class="flex flex-wrap items-center justify-between gap-1 border-b px-3 py-2">
            <Popover.Title class="font-semibold">{$t("notify.title")}</Popover.Title>
            <div class="flex gap-1">
                <Button
                    size="xs"
                    variant="ghost"
                    disabled={!unread || !!pending.size}
                    onclick={() => mutate(bulkKey, (api) => api.MarkAllRead())}
                >
                    {$t("notify.markAll")}
                </Button>
                <Button
                    size="xs"
                    variant="ghost"
                    disabled={!items.length || !!pending.size}
                    onclick={() => mutate(bulkKey, (api) => api.Clear())}
                >
                    {$t("notify.clear")}
                </Button>
            </div>
        </div>
        <div class="flex flex-wrap items-center gap-2 border-b px-3 py-2 text-xs">
            <label for="notify-dnd" class="flex items-center gap-2">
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
            <div class="ms-auto flex items-center gap-1">
                <Button
                    size="xs"
                    variant="ghost"
                    aria-pressed={!unreadOnly}
                    class={!unreadOnly ? "bg-selection text-selection-foreground" : undefined}
                    onclick={() => (unreadOnly = false)}
                >
                    {$t("notify.all")}
                </Button>
                <Button
                    size="xs"
                    variant="ghost"
                    aria-pressed={unreadOnly}
                    class={unreadOnly ? "bg-selection text-selection-foreground" : undefined}
                    onclick={() => (unreadOnly = true)}
                >
                    {$t("notify.new")}
                </Button>
                <Select
                    class="px-1 text-xs"
                    aria-label={$t("notify.severityFilter")}
                    bind:value={severity}
                >
                    <option value="">{$t("notify.allSeverities")}</option>
                    {#each notificationSeverities as option (option)}
                        <option value={option}>{$t("notify.severity." + option)}</option>
                    {/each}
                </Select>
            </div>
        </div>
        {#if failed}<ErrorState class="px-3 py-2 text-xs" message={$t("notify.operationFailed")} />{/if}
        {#if $notifications.status === "loading"}
            <LoadingState class="px-3 py-3 text-xs" message={$t("system.loading")} />
        {:else if $notifications.status === "error"}
            <ErrorState class="px-3 py-3 text-xs" message={$t($notifications.error)} />
        {:else}
            <ul class="max-h-[min(26rem,60vh)] divide-y overflow-auto">
                {#each visibleItems as item (item.id)}
                    {@const content = notificationContent(item, $notificationSources)}
                    {@const Icon = icons[content.severity]}
                    <li class="flex items-start gap-2 px-3 py-2 {item.read ? '' : 'bg-muted/60'}">
                        <Icon aria-hidden="true" class="mt-0.5 size-4 shrink-0 {severityStyles[content.severity]}" />
                        <div class="min-w-0 flex-1">
                            <p class="text-sm font-semibold wrap-anywhere">{$t(content.title)}</p>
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
                                        <Button
                                            size="xs"
                                            variant="outline"
                                            {disabled}
                                            title={disabled ? $t("notify.actionUnavailable") : undefined}
                                            onclick={() => {
                                                $notificationCenterOpen = false;
                                                void change(() => openNotificationAction(item, wire));
                                            }}
                                        >
                                            {action ? titleOf(action.title, $t) : $t("notify.actionUnavailable")}
                                        </Button>
                                    {/each}
                                </div>
                            {/if}
                        </div>
                        <Button
                            size="icon-xs"
                            variant="ghost"
                            disabled={item.read || pending.has(bulkKey) || pending.has(item.id)}
                            title={$t("notify.markRead")}
                            aria-label={$t("notify.markReadNamed", $t(content.title))}
                            onclick={() => mutate(item.id, (api) => api.MarkRead(item.id))}
                        >
                            <Check />
                        </Button>
                        <Button
                            size="icon-xs"
                            variant="ghost"
                            disabled={pending.has(bulkKey) || pending.has(item.id)}
                            title={$t("notify.dismiss")}
                            aria-label={$t("notify.dismissNamed", $t(content.title))}
                            onclick={() => mutate(item.id, (api) => api.Dismiss(item.id))}
                        >
                            <X />
                        </Button>
                    </li>
                {:else}
                    <li>
                        <EmptyState class="px-3 py-4 text-xs" message={$t(
                            !items.length
                                ? "notify.empty"
                                : unreadOnly && !severity
                                  ? "notify.noUnread"
                                  : "notify.noMatches"
                        )} />
                    </li>
                {/each}
            </ul>
        {/if}
    </Popover.Content>
</Popover.Root>
<Toaster theme={$theme} closeButton position="bottom-right" />
