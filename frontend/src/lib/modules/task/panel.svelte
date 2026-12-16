<script lang="ts">
    import { PanelFeedback, PanelToolbar, PanelFilter, PanelAction, OperationStatus } from "@milo-platform/ui/panel";
    import { Progress } from "@milo-platform/ui/progress";
    import { ObjectPresenter } from "@milo-platform/view/presentation";
    import { DataTable, type TableColumn } from "@milo-platform/view/table";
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
    let rows = $derived(showActive ? [...active, ...history] : history);
    let emptyMessage = $derived(filter === "running" ? "task.noneActive" : filter ? "task.noMatching" : "task.noneRecent");
    let columns = $derived<TableColumn[]>([
        { id: "task", title: $t("task.column.name") },
        { id: "status", title: $t("task.column.status"), width: "7rem" },
        { id: "owner", title: $t("task.column.owner"), width: "7rem" },
        { id: "elapsed", title: $t("task.column.elapsed"), align: "end", width: "5rem" },
        { id: "completed", title: $t("task.column.completed"), width: "8rem" },
        { id: "progress", title: $t("task.column.progress"), width: "7rem" },
    ]);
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
    <div class="flex h-full min-h-0 flex-col">
        {#if failure && $tasks.status === "ready"}<PanelFeedback kind="error" inset message={failure} />{/if}
        <!-- svelte-ignore a11y_no_noninteractive_tabindex (keyboard access to the named scroll region) -->
        <div
            bind:this={list}
            onscroll={(event) => (scrollTop = event.currentTarget.scrollTop)}
            class="min-h-0 flex-1 overflow-auto"
            role="region"
            tabindex="0"
            aria-label={$t("task.title")}
        >
            {#if $tasks.status === "loading"}
                <PanelFeedback kind="loading" inset message={$t("system.loading")} />
            {:else if $tasks.status === "error"}
                <PanelFeedback kind="error" inset message={$t($tasks.error)} />
            {:else if !rows.length}
                <PanelFeedback kind="empty" inset message={$t(emptyMessage)} />
            {:else}
                <DataTable
                    items={rows}
                    {columns}
                    keyOf={(item) => item.run}
                    actions={{ label: $t("task.column.actions"), render: taskActions }}
                    aria-label={$t("task.title")}
                    minWidth="50rem"
                    scroll={false}
                    sticky
                    variant="panel"
                >
                    {#snippet cell(item, column)}
                        {#if column.id === "task"}
                            <ObjectPresenter kind="task" presenters={taskPresenters} value={taskPresentation($t({ en: item.title, ru: item.titleRU }), item.status === "running" ? item.description : undefined)} />
                            {#if item.errorSummary}
                                <p class="text-destructive whitespace-pre-wrap">{$t(item.errorSummaryKey || { en: item.errorSummary })}</p>
                            {/if}
                        {:else if column.id === "status"}
                            <OperationStatus state={item.status} label={$t("task.status." + item.status)} />
                        {:else if column.id === "owner"}
                            {item.owner}
                        {:else if column.id === "elapsed"}
                            <span class="tabular-nums">
                                {item.status === "running" ? taskElapsed(item, now) : item.completed ? taskElapsed(item) : ""}
                            </span>
                        {:else if column.id === "completed" && item.completed}
                            <time datetime={item.completed}>{completedTime.format(new Date(item.completed))}</time>
                        {:else if column.id === "progress" && item.status === "running"}
                            {@const progress = item.progress == null ? undefined : percent(item.progress)}
                            <span class="text-muted-foreground tabular-nums">
                                {progress === undefined ? $t("task.working") : percentLabel.format(progress / 100)}
                            </span>
                            <Progress
                                aria-label={$t("task.progressNamed", $t({ en: item.title, ru: item.titleRU }))}
                                value={progress}
                                indeterminate={progress === undefined}
                            />
                        {/if}
                    {/snippet}
                </DataTable>
            {/if}
        </div>
    </div>
{/if}

{#snippet taskActions(item: Task)}
    {#if item.status === "running"}
        {@const cancelling = item.cancellationRequested || pending.has(item.run)}
        {#if cancelling || item.canCancel}
            <PanelAction
                label={$t(cancelling ? "task.cancelling" : "system.cancel")}
                disabled={cancelling}
                aria-label={cancelling ? $t("task.cancelling") : $t("task.cancelNamed", $t({ en: item.title, ru: item.titleRU }))}
                onclick={() => cancel(item)}
            >
                <X aria-hidden="true" data-icon="inline-start" />
            </PanelAction>
        {/if}
    {/if}
{/snippet}
