<script lang="ts">
    import { Select } from "@milo-platform/ui/select";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { Button } from "@milo-platform/ui/button";
    import { Progress } from "@milo-platform/ui/progress";
    import { ObjectPresenter } from "@milo-platform/view/presentation";
    import { taskPresentation, taskPresenters } from "./presenter";
    import type { PanelProps } from "@milo-platform/workbench/contributions";
    import { dateTime, numberFormat, t } from "$lib/i18n";
    import { Ban, CircleAlert, CircleCheck, Hourglass } from "@lucide/svelte";
    import { Portal } from "bits-ui";
    import { untrack } from "svelte";
    import { SvelteSet } from "svelte/reactivity";
    import type { Task } from "../../../../bindings/github.com/pavlith/milo/services/task/models";
    import { acknowledgeTaskCancellations, percent, requestTaskCancellation, taskElapsed } from "./tasks";
    import { useSystemState } from "$lib/modules/system-state";
    const { taskAPI, tasks } = useSystemState();

    let { visible, toolbar }: PanelProps = $props();
    let active = $derived($tasks.status === "ready" ? ($tasks.value.active ?? []) : []);
    let hasActive = $derived(active.length > 0);
    let completed = $derived($tasks.status === "ready" ? ($tasks.value.completed ?? []) : []);
    const statuses = ["running", "succeeded", "failed", "cancelled"] as const;
    let filter = $state<(typeof statuses)[number] | "">("");
    let showActive = $derived(!filter || filter === "running");
    let history = $derived((filter ? completed.filter(({ status }) => status === filter) : completed).toReversed());
    let completedTime = $derived($dateTime({ dateStyle: "medium", timeStyle: "short" }));
    let percentLabel = $derived($numberFormat({ style: "percent" }));
    let now = $state(Date.now());
    let failure = $state("");
    let list = $state<HTMLDivElement>();
    let scrollTop = 0;
    const pending = new SvelteSet<number>();
    const icons = { "": Hourglass, running: Hourglass, succeeded: CircleCheck, failed: CircleAlert, cancelled: Ban };

    $effect(() => {
        if ($tasks.status !== "ready") return;
        const running = active;
        untrack(() => acknowledgeTaskCancellations(running, pending));
    });

    $effect(() => {
        if (!visible || !showActive || !hasActive) return;
        now = Date.now();
        const timer = setInterval(() => (now = Date.now()), 1_000);
        return () => clearInterval(timer);
    });

    $effect(() => {
        if (list) list.scrollTop = scrollTop;
    });

    async function cancel(item: Task) {
        failure = "";
        try {
            await requestTaskCancellation(item, pending, async (id, run) => (await taskAPI()).Cancel(id, run));
        } catch (cause) {
            if (active.some(({ run, cancellationRequested }) => run === item.run && !cancellationRequested)) {
                failure = String(cause);
            }
        }
    }
</script>

{#if visible}
    {#if toolbar}
        <Portal to={toolbar}>
            <label class="flex min-w-0 flex-wrap items-center gap-1 text-xs">
                {$t("task.filterStatus")}
                <Select bind:value={filter} class="px-1 text-xs">
                    <option value="">{$t("task.allStatuses")}</option>
                    {#each statuses as status (status)}
                        <option value={status}>{$t("task.status." + status)}</option>
                    {/each}
                </Select>
            </label>
        </Portal>
    {/if}
    <div
        bind:this={list}
        onscroll={(event) => (scrollTop = event.currentTarget.scrollTop)}
        class="h-full overflow-auto px-3 py-2 text-xs"
    >
        {#if $tasks.status === "loading"}
            <LoadingState message={$t("system.loading")} />
        {:else if $tasks.status === "error"}
            <ErrorState message={$t($tasks.error)} />
        {:else}
            {#if failure}<ErrorState class="pb-2" message={failure} />{/if}
            {#if showActive}
                <h3 class="text-muted-foreground font-semibold">{$t("task.active")}</h3>
                <ul class="divide-y">
                    {#each active as item (item.run)}
                        {@const elapsed = taskElapsed(item, now)}
                        {@const cancelling = item.cancellationRequested || pending.has(item.run)}
                        {@const progress = item.progress == null ? undefined : percent(item.progress)}
                        <li class="flex flex-col gap-1.5 py-2">
                            <div class="flex flex-wrap items-start justify-between gap-x-3 gap-y-1">
                                <div class="min-w-0 flex-1">
                                    <ObjectPresenter kind="task" presenters={taskPresenters} value={taskPresentation($t({ en: item.title, ru: item.titleRU }), item.description)} />
                                    <div class="text-muted-foreground flex flex-wrap gap-x-2">
                                        <span class="wrap-anywhere">{item.owner}</span>
                                        <span class="tabular-nums" title={$t("task.elapsed", elapsed)}>
                                            {elapsed}
                                        </span>
                                    </div>
                                </div>
                                <div class="flex shrink-0 items-center gap-2">
                                    <span class="text-muted-foreground tabular-nums">
                                        {progress === undefined ? $t("task.working") : percentLabel.format(progress / 100)}
                                    </span>
                                    {#if cancelling || item.canCancel}
                                        <Button
                                            size="xs"
                                            variant="outline"
                                            disabled={cancelling}
                                            aria-label={cancelling
                                                ? $t("task.cancelling")
                                                : $t("task.cancelNamed", $t({ en: item.title, ru: item.titleRU }))}
                                            onclick={() => cancel(item)}
                                        >
                                            {$t(cancelling ? "task.cancelling" : "system.cancel")}
                                        </Button>
                                    {/if}
                                </div>
                            </div>
                            <Progress
                                class="h-1"
                                aria-label={$t("task.progressNamed", $t({ en: item.title, ru: item.titleRU }))}
                                value={progress}
                                indeterminate={progress === undefined}
                            />
                        </li>
                    {:else}
                        <li class="py-2">
                            <EmptyState class="text-muted-foreground" role="status" message={$t("task.noneActive")} />
                        </li>
                    {/each}
                </ul>
            {/if}
            {#if filter !== "running"}
                <h3 class={["text-muted-foreground font-semibold", showActive && "mt-2 border-t pt-2"]}>
                    {$t("task.recent")}
                </h3>
                <ul class="divide-y">
                    {#each history as item (item.run)}
                        {@const Icon = icons[item.status]}
                        {@const elapsed = item.completed ? taskElapsed(item) : ""}
                        <li class="flex items-start gap-2 py-2">
                            <Icon
                                aria-hidden="true"
                                class="mt-0.5 size-4 shrink-0 {item.status === 'failed'
                                    ? 'text-destructive'
                                    : 'text-muted-foreground'}"
                            />
                            <div class="min-w-0 flex-1">
                                <ObjectPresenter kind="task" presenters={taskPresenters} value={taskPresentation($t({ en: item.title, ru: item.titleRU }))} />
                                <div class="text-muted-foreground flex flex-wrap gap-x-2">
                                    <span>{$t("task.status." + item.status)}</span>
                                    <span class="wrap-anywhere">{item.owner}</span>
                                    {#if item.completed}
                                        <span class="tabular-nums" title={$t("task.elapsed", elapsed)}>
                                            {elapsed}
                                        </span>
                                        <time datetime={item.completed}>
                                            {completedTime.format(new Date(item.completed))}
                                        </time>
                                    {/if}
                                </div>
                                {#if item.errorSummary}
                                    <p class="text-destructive mt-1 wrap-anywhere whitespace-pre-wrap">
                                        {$t(item.errorSummaryKey || { en: item.errorSummary })}
                                    </p>
                                {/if}
                            </div>
                        </li>
                    {:else}
                        <li class="py-2">
                            <EmptyState
                                class="text-muted-foreground"
                                role="status"
                                message={$t(filter ? "task.noMatching" : "task.noneRecent")}
                            />
                        </li>
                    {/each}
                </ul>
            {/if}
        {/if}
    </div>
{/if}
