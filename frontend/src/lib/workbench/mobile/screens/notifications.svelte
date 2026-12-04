<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import ListView from "@milo-platform/view/list-view.svelte";
    import ListItem from "@milo-platform/view/list-item.svelte";
    import { dateTime, t } from "$lib/i18n";
    import { titleOf } from "@milo-platform/workbench/actions/registry";
    import { actionReference } from "$lib/modules/command-backend";
    import { filterNotifications } from "$lib/modules/notify/inbox";
    import { runGuarded } from "$lib/modules/operation-guard";
    import { useSystemState } from "$lib/modules/system-state";
    import { SvelteSet } from "svelte/reactivity";
    import State from "@milo-platform/workbench/mobile/components/state.svelte";
    import { getMobileContext } from "../context";

    const {
        runtime: { actions, lifetime },
    } = getMobileContext();
    const { notifications, notificationAPI } = useSystemState();
    const items = $derived(
        $notifications.status === "ready" ? filterNotifications($notifications.value.items ?? [], false, "") : []
    );
    const unread = $derived(items.some((item) => !item.read));
    const pending = new SvelteSet<string>();
    const bulkKey = "";
    let failed = $state(false);
    let timeLabel = $derived($dateTime({ dateStyle: "medium", timeStyle: "short" }));

    async function mutate(id: string, run: (api: Awaited<ReturnType<typeof notificationAPI>>) => PromiseLike<void>) {
        if (pending.has(bulkKey) || (id === bulkKey && pending.size)) return;
        failed = false;
        try {
            await runGuarded(pending, [id], async () => run(await notificationAPI()));
        } catch {
            if (!lifetime.signal.aborted) failed = true;
        }
    }
</script>

{#if failed}<State state="error" message={$t("mobile.notify.updateError")} />{/if}
{#if $notifications.status === "loading"}
    <State state="loading" message={$t("system.loading")} />
{:else if $notifications.status === "error"}
    <State state="error" message={$t("mobile.system.loadError", $t("notify.title"))} />
{:else if !items.length}
    <State state="empty" message={$t("notify.empty")} />
{:else}
    <div class="flex flex-wrap gap-2">
        <Button
            variant="outline"
            disabled={!unread || !!pending.size}
            onclick={() => void mutate(bulkKey, (api) => api.MarkAllRead())}
        >
            {$t("notify.markAll")}
        </Button>
        <Button variant="outline" disabled={!!pending.size} onclick={() => void mutate(bulkKey, (api) => api.Clear())}>
            {$t("notify.clear")}
        </Button>
    </div>
    <ListView class="mobile-panel divide-y" role="list" {items} keyOf={(item) => item.id}>
        {#snippet row(item)}
            {@const blocked = pending.has(bulkKey) || pending.has(item.id)}
            <ListItem class="mobile-record">
                <div class="text-muted-foreground flex flex-wrap gap-x-2 text-xs">
                    <span class:text-destructive={item.severity === "error"}>
                        {$t("notify.severity." + (item.severity || "info"))}
                    </span>
                    <time datetime={item.time}>{timeLabel.format(new Date(item.time))}</time>
                    {#if !item.read}<span class="text-primary font-semibold">{$t("notify.new")}</span>{/if}
                </div>
                <p class="font-semibold">{$t({ en: item.title, ru: item.titleRU })}</p>
                {#if item.description}<p class="text-muted-foreground whitespace-pre-wrap">{$t(item.descriptionKey || { en: item.description, ru: item.descriptionRU })}</p>{/if}
                <div class="flex flex-wrap gap-2">
                    {#each item.actions ?? [] as wire}
                        {@const ref = actionReference(wire)}
                        {@const action = $actions.find(({ id }) => id === ref.id)}
                        <Button
                            variant="secondary"
                            disabled={!action || actions.status(ref, item.owner) !== "enabled"}
                            onclick={() => void actions.invoke(ref, item.owner, { signal: lifetime.signal })}
                        >
                            {action ? titleOf(action.title, $t) : $t("notify.actionUnavailable")}
                        </Button>
                    {/each}
                    {#if !item.read}
                        <Button
                            variant="ghost"
                            disabled={blocked}
                            aria-label={$t("notify.markReadNamed", $t({ en: item.title, ru: item.titleRU }))}
                            onclick={() => void mutate(item.id, (api) => api.MarkRead(item.id))}
                        >
                            {$t("notify.markRead")}
                        </Button>
                    {/if}
                    <Button
                        variant="ghost"
                        disabled={blocked}
                        aria-label={$t("notify.dismissNamed", $t({ en: item.title, ru: item.titleRU }))}
                        onclick={() => void mutate(item.id, (api) => api.Dismiss(item.id))}
                    >
                        {$t("notify.dismiss")}
                    </Button>
                </div>
            </ListItem>
        {/snippet}
    </ListView>
{/if}
