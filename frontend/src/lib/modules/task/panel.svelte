<script lang="ts">
    import { PanelFeedback, OperationRow, PanelToolbar, PanelFilter, PanelAction, OperationStatus } from "@milo-platform/ui/panel";
    import { ObjectPresenter } from "@milo-platform/view/presentation";
    import { taskPresentation, taskPresenters } from "./presenter";
    import type { PanelProps } from "@milo-platform/workbench/contributions";
    import { dateTime, numberFormat, t } from "$lib/i18n";
    import { X } from "@lucide/svelte";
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
            <PanelToolbar label={$t("task.filterStatus")}>
                <PanelFilter bind:value={filter} label={$t("task.filterStatus")}>
                    <option value="">{$t("task.allStatuses")}</option>
                    {#each statuses as status (status)}
                        <option value={status}>{$t("task.status." + status)}</option>
                    {/each}
                </PanelFilter>
            </PanelToolbar>
        </Portal>
    {/if}
    <div
        bind:this={list}
        onscroll={(event) => (scrollTop = event.currentTarget.scrollTop)}
        class="milo-panel-body h-full overflow-auto"
    >
        {#if $tasks.status === "loading"}
            <PanelFeedback kind="loading" message={$t("system.loading")} />
        {:else if $tasks.status === "error"}
            <PanelFeedback kind="error" message={$t($tasks.error)} />
        {:else}
            {#if failure}<PanelFeedback kind="error" class="pb-2" message={failure} />{/if}
            {#if showActive}
                <h3 class="text-muted-foreground font-semibold">{$t("task.active")}</h3>
                <ul class="divide-y">
                    {#each active as item (item.run)}
                        {@const elapsed = taskElapsed(item, now)}
                        {@const cancelling = item.cancellationRequested || pending.has(item.run)}
                        {@const progress = item.progress == null ? undefined : percent(item.progress)}
                        <OperationRow progress={{ label: $t("task.progressNamed", $t({ en: item.title, ru: item.titleRU })), value: progress }}>
                            <ObjectPresenter kind="task" presenters={taskPresenters} value={taskPresentation($t({ en: item.title, ru: item.titleRU }), item.description)} />
                            {#snippet metadata()}
                                <OperationStatus state={item.status} label={$t("task.status." + item.status)} />
                                <span class="wrap-anywhere">{item.owner}</span>
                                <span class="tabular-nums" title={$t("task.elapsed", elapsed)}>{elapsed}</span>
                            {/snippet}
                            {#snippet actions()}
                                <span class="text-muted-foreground tabular-nums">
                                    {progress === undefined ? $t("task.working") : percentLabel.format(progress / 100)}
                                </span>
                                {#if cancelling || item.canCancel}
                                    <PanelAction
                                        label={$t(cancelling ? "task.cancelling" : "system.cancel")}
                                        disabled={cancelling}
                                        aria-label={cancelling
                                            ? $t("task.cancelling")
                                            : $t("task.cancelNamed", $t({ en: item.title, ru: item.titleRU }))}
                                        onclick={() => cancel(item)}
                                    >
                                        <X aria-hidden="true" data-icon="inline-start" />
                                    </PanelAction>
                                {/if}
                            {/snippet}
                        </OperationRow>
                    {:else}
                        <li class="py-2">
                            <PanelFeedback kind="empty" message={$t("task.noneActive")} />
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
                        {@const elapsed = item.completed ? taskElapsed(item) : ""}
                        <OperationRow>
                            <ObjectPresenter kind="task" presenters={taskPresenters} value={taskPresentation($t({ en: item.title, ru: item.titleRU }))} />
                            {#snippet metadata()}
                                <OperationStatus state={item.status} label={$t("task.status." + item.status)} />
                                <span class="wrap-anywhere">{item.owner}</span>
                                {#if item.completed}
                                    <span class="tabular-nums" title={$t("task.elapsed", elapsed)}>{elapsed}</span>
                                    <time datetime={item.completed}>{completedTime.format(new Date(item.completed))}</time>
                                {/if}
                            {/snippet}
                            {#snippet details()}
                                {#if item.errorSummary}
                                    <p class="text-destructive mt-1 wrap-anywhere whitespace-pre-wrap">
                                        {$t(item.errorSummaryKey || { en: item.errorSummary })}
                                    </p>
                                {/if}
                            {/snippet}
                        </OperationRow>
                    {:else}
                        <li class="py-2">
                            <PanelFeedback kind="empty" message={$t(filter ? "task.noMatching" : "task.noneRecent")} />
                        </li>
                    {/each}
                </ul>
            {/if}
        {/if}
    </div>
{/if}
