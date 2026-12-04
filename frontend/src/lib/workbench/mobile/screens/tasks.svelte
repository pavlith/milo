<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import { Progress } from "@milo-platform/ui/progress";
    import ObjectPresenter from "@milo-platform/view/object-presenter.svelte";
    import { taskPresentation, taskPresenters } from "$lib/modules/task/presenter";
    import { dateTime, numberFormat, t } from "$lib/i18n";
    import { useSystemState } from "$lib/modules/system-state";
    import {
        acknowledgeTaskCancellations,
        percent,
        requestTaskCancellation,
        taskElapsed,
    } from "$lib/modules/task/tasks";
    import { untrack } from "svelte";
    import { SvelteSet } from "svelte/reactivity";
    import type { Task } from "../../../../../bindings/github.com/pavlith/milo/services/task/models";
    import Section from "@milo-platform/workbench/mobile/components/section.svelte";
    import State from "@milo-platform/workbench/mobile/components/state.svelte";
    import { getMobileContext } from "../context";

    const {
        visible,
        runtime: { lifetime },
    } = getMobileContext();
    const { tasks, taskAPI } = useSystemState();
    const active = $derived($tasks.status === "ready" ? ($tasks.value.active ?? []) : []);
    const completed = $derived($tasks.status === "ready" ? ($tasks.value.completed ?? []).toReversed() : []);
    const hasActive = $derived(active.length > 0);
    const pending = new SvelteSet<number>();
    let completedTime = $derived($dateTime({ dateStyle: "medium", timeStyle: "short" }));
    let percentLabel = $derived($numberFormat({ style: "percent" }));
    let now = $state(Date.now());
    let failed = $state(false);

    $effect(() => {
        if (!hasActive || !$visible) return;
        now = Date.now();
        const timer = setInterval(() => (now = Date.now()), 1_000);
        return () => clearInterval(timer);
    });
    $effect(() => {
        const runs = active;
        untrack(() => acknowledgeTaskCancellations(runs, pending));
    });

    async function cancel(item: Task) {
        failed = false;
        try {
            await requestTaskCancellation(item, pending, async (id, run) => (await taskAPI()).Cancel(id, run));
        } catch {
            if (!lifetime.signal.aborted) failed = true;
        }
    }
</script>

{#snippet summary(item: Task, elapsed: string)}
    <ObjectPresenter kind="task" presenters={taskPresenters} value={taskPresentation($t({ en: item.title, ru: item.titleRU }), item.description, true)} />
    <p class="text-muted-foreground flex flex-wrap gap-x-2 text-xs">
        <span class:text-destructive={item.status === "failed"}>{$t("task.status." + item.status)}</span>
        <span>{item.owner}</span>
        {#if elapsed}<span class="tabular-nums">{$t("task.elapsed", elapsed)}</span>{/if}
        {#if item.completed}<time datetime={item.completed}>{completedTime.format(new Date(item.completed))}</time>{/if}
    </p>
{/snippet}

{#if $tasks.status === "loading"}
    <State state="loading" message={$t("system.loading")} />
{:else if $tasks.status === "error"}
    <State state="error" message={$t("mobile.system.loadError", $t("task.title"))} />
{:else}
    {#if failed}<State state="error" message={$t("mobile.task.cancelError")} />{/if}
    <Section title={$t("task.active")}>
        {#each active as item (item.run)}
            {@const progress = item.progress == null ? undefined : percent(item.progress)}
            {@const cancelling = item.cancellationRequested || pending.has(item.run)}
            <li class="mobile-record">
                {@render summary(item, taskElapsed(item, now))}
                <Progress
                    class="h-2"
                    value={progress}
                    indeterminate={progress === undefined}
                    aria-label={$t("task.progressNamed", $t({ en: item.title, ru: item.titleRU }))}
                />
                <div class="flex min-w-0 flex-wrap items-center justify-between gap-2">
                    <span class="text-muted-foreground tabular-nums">
                        {progress === undefined ? $t("task.working") : percentLabel.format(progress / 100)}
                    </span>
                    {#if item.canCancel || cancelling}
                        <Button
                            variant="outline"
                            disabled={cancelling}
                            aria-label={cancelling ? $t("task.cancelling") : $t("task.cancelNamed", $t({ en: item.title, ru: item.titleRU }))}
                            onclick={() => void cancel(item)}
                        >
                            {$t(cancelling ? "task.cancelling" : "system.cancel")}
                        </Button>
                    {/if}
                </div>
            </li>
        {:else}
            <li class="mobile-record text-muted-foreground">{$t("task.noneActive")}</li>
        {/each}
    </Section>

    <Section title={$t("task.recent")}>
        {#each completed as item (item.run)}
            <li class="mobile-record">
                {@render summary(item, item.completed ? taskElapsed(item) : "")}
                {#if item.errorSummary}<p class="text-destructive whitespace-pre-wrap">{$t(item.errorSummaryKey || { en: item.errorSummary })}</p>{/if}
            </li>
        {:else}
            <li class="mobile-record text-muted-foreground">{$t("task.noneRecent")}</li>
        {/each}
    </Section>
{/if}
