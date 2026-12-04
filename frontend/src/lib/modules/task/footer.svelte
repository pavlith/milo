<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import { Progress } from "@milo-platform/ui/progress";
    import { useActions } from "@milo-platform/workbench/actions/context";
    import { actionIDs } from "@milo-platform/workbench/actions/ids";
    import { t } from "$lib/i18n";
    import { ListTodo } from "@lucide/svelte";
    import { aggregateProgress, percent } from "./tasks";
    import { useSystemState } from "$lib/modules/system-state";
    const { tasks } = useSystemState();

    const actions = useActions();
    let active = $derived($tasks.status === "ready" ? ($tasks.value.active ?? []) : []);
    let progress = $derived(aggregateProgress(active));
    let value = $derived(progress === undefined ? undefined : percent(progress));
    let label = $derived(
        $t("task.runningCount", active.length) + " · " + (value === undefined ? $t("task.working") : value + "%")
    );
</script>

{#if active.length}
    <Button
        size="xs"
        variant="ghost"
        class="text-foreground h-5 cursor-pointer gap-1 px-1.5"
        title={label}
        aria-label={label}
        onclick={() => void actions.invoke({ id: actionIDs.tasks }, "milo.task")}
    >
        <ListTodo class="size-toolbar-icon" />
        <span class="tabular-nums">{active.length}</span>
        <Progress aria-hidden="true" {value} indeterminate={value === undefined} class="h-1 w-8" />
        {#if value !== undefined}<span class="tabular-nums">{value}%</span>{/if}
    </Button>
{/if}
