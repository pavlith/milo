<script lang="ts">
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { Select } from "@milo-platform/ui/select";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { DataTable } from "@milo-platform/view/table";
    import type { TableColumn } from "@milo-platform/view/table";
    import type { PanelProps } from "@milo-platform/workbench/contributions";
    import { language, t } from "$lib/i18n";
    import { useActions } from "@milo-platform/workbench/actions/context";
    import { actionIDs } from "@milo-platform/workbench/actions/ids";
    import { ArrowDownToLine, Copy, Trash2 } from "@lucide/svelte";
    import { copyLogText } from "$lib/platform/desktop/services";
    import { Portal } from "bits-ui";
    import { untrack } from "svelte";
    import { SvelteSet } from "svelte/reactivity";
    import {
        atLogBottom,
        copyText,
        fieldsText,
        filterLogs,
        levels,
        logTimeFormatter,
        severityClass,
        type LogLevel,
    } from "./records";
    import type { Snapshot } from "../../../../bindings/github.com/pavlith/milo/services/logger/models";
    import type { ProjectionState } from "../projection";
    import { useSystemState } from "$lib/modules/system-state";
    const { output } = useSystemState();

    let { toolbar, visible }: PanelProps = $props();
    const actions = useActions();
    const selectClass = "max-w-24 px-1 text-xs";
    let level = $state<LogLevel>("");
    let owner = $state("");
    let query = $state("");
    let following = $state(true);
    let error = $state("");
    let list = $state<HTMLDivElement>();
    let listHeight = $state(0);
    let listWidth = $state(0);
    let scrollTop = 0;
    const selected = new SvelteSet<number>();
    let snapshot = $state.raw<ProjectionState<Snapshot>>({ status: "loading" });
    // The Go logger retains its bounded history while this view is hidden.
    // Reopening subscribes before loading a fresh snapshot through the projection.
    $effect(() => {
        if (visible) return output.subscribe((next) => (snapshot = next));
    });
    let records = $derived(snapshot.status === "ready" ? (snapshot.value.records ?? []) : []);
    let owners = $derived([...new Set(records.map(({ owner }) => owner))].sort());
    let matching = $derived(filterLogs(records, level, owner, query));
    let canClear = $derived.by(() => {
        $actions;
        return !!actions.lookup(actionIDs.clearOutput);
    });

    $effect(() => {
        if (!visible || snapshot.status !== "ready") return;
        const oldest = records[0]?.id ?? Infinity;
        // Go assigns increasing IDs and only evicts from the front.
        untrack(() => {
            for (const id of selected) if (id < oldest) selected.delete(id);
        });
    });

    $effect(() => {
        if (!visible || snapshot.status !== "ready" || !list || !listHeight || !listWidth) return;
        matching;
        if (following) list.scrollTop = list.scrollHeight;
        else list.scrollTop = scrollTop;
    });

    function onScroll(event: Event & { currentTarget: HTMLDivElement }) {
        if (!visible || snapshot.status !== "ready") return;
        scrollTop = event.currentTarget.scrollTop;
        following = atLogBottom(event.currentTarget);
    }

    function scrollToBottom() {
        following = true;
        if (list) list.scrollTop = list.scrollHeight;
    }

    async function copy() {
        error = "";
        try {
            await copyLogText(copyText(matching, selected));
        } catch (cause) {
            error = String(cause);
        }
    }
    let logTime = $derived(logTimeFormatter($language));
    let columns = $derived<TableColumn[]>([
        { id: "select", title: $t("output.column.select"), width: "3.5rem", cellClass: "px-2 py-1 text-start" },
        { id: "time", title: $t("output.column.time"), width: "16ch", cellClass: "px-1 py-1 text-start" },
        { id: "level", title: $t("output.column.level"), width: "8ch", cellClass: "px-1 py-1 text-start" },
        { id: "message", title: $t("output.column.message"), cellClass: "px-2 py-1 text-start" },
    ]);
</script>

{#if visible}
    <div class="flex h-full min-h-0 flex-col">
        {#if error}<ErrorState class="text-destructive px-2 py-1 text-xs" message={error} />{/if}
        <div
            bind:this={list}
            bind:clientHeight={listHeight}
            bind:clientWidth={listWidth}
            onscroll={onScroll}
            class="min-h-0 flex-1 overflow-auto [overflow-anchor:none]"
        >
            {#if snapshot.status === "loading"}
                <LoadingState class="text-muted-foreground px-3 py-2 text-xs" message={$t("system.loading")} />
            {:else if snapshot.status === "error"}
                <ErrorState class="text-destructive px-3 py-2 text-xs" message={$t(snapshot.error)} />
            {:else if !matching.length}
                <EmptyState class="text-muted-foreground px-3 py-2 text-xs" role="status" message={$t(records.length ? "output.empty" : "output.noLogs")} />
            {:else}
                <DataTable
                    items={matching}
                    {columns}
                    scroll={false}
                    keyOf={(record) => record.id}
                    selected={(record) => selected.has(record.id)}
                    rowClass={() => "align-baseline"}
                    class="w-full table-fixed border-collapse font-mono text-xs"
                    aria-label={$t("output.title")}
                >
                    {#snippet cell(record, column)}
                        {#if column.id === "select"}
                            <Checkbox
                                checked={selected.has(record.id)}
                                aria-label={$t("output.select", record.id)}
                                onchange={(event) =>
                                    event.currentTarget.checked ? selected.add(record.id) : selected.delete(record.id)}
                            />
                        {:else if column.id === "time"}
                            <time datetime={record.time} title={record.time} class="text-muted-foreground tabular-nums">
                                {logTime(record)}
                            </time>
                        {:else if column.id === "level"}
                            <span class="block rounded-sm text-center font-semibold uppercase {severityClass(record.level)}">
                                {record.level}
                            </span>
                        {:else}
                            {@const fields = fieldsText(record)}
                            <div class="min-w-0 wrap-anywhere whitespace-pre-wrap">
                                <span class="text-muted-foreground">{record.owner}</span>
                                {record.message}
                                {#if fields}<span class="text-muted-foreground">{fields}</span>{/if}
                            </div>
                        {/if}
                    {/snippet}
                </DataTable>
            {/if}
        </div>
    </div>

    {#if toolbar}
        <Portal to={toolbar}>
            <div class="flex min-w-0 flex-wrap items-center gap-1">
                <Select aria-label={$t("output.level")} bind:value={level} class={selectClass}>
                    <option value="">{$t("output.allLevels")}</option>
                    {#each levels as item (item)}
                        <option value={item}>{$t("settings.option." + item)}</option>
                    {/each}
                </Select>
                <Select aria-label={$t("output.owner")} bind:value={owner} class={selectClass}>
                    <option value="">{$t("output.allOwners")}</option>
                    {#if owner && !owners.includes(owner)}<option value={owner}>{owner}</option>{/if}
                    {#each owners as item (item)}<option value={item}>{item}</option>{/each}
                </Select>
                <Input
                    bind:value={query}
                    type="search"
                    class="h-7 min-w-20 flex-1 text-xs"
                    aria-label={$t("output.filter")}
                    placeholder={$t("output.filter")}
                />
                <div class="ml-auto flex shrink-0 items-center gap-1">
                    <Button
                        size="icon-xs"
                        variant="ghost"
                        class={!following ? "bg-selection text-selection-foreground" : undefined}
                        disabled={!matching.length}
                        onclick={scrollToBottom}
                        title={$t("output.scrollToBottom")}
                        aria-label={$t("output.scrollToBottom")}
                    >
                        <ArrowDownToLine />
                    </Button>
                    <Button
                        size="icon-xs"
                        variant="ghost"
                        disabled={!matching.length}
                        onclick={copy}
                        title={$t("output.copy")}
                        aria-label={$t("output.copy")}
                    >
                        <Copy />
                    </Button>
                    <Button
                        size="icon-xs"
                        variant="ghost"
                        disabled={!records.length || !canClear}
                        onclick={() => void actions.invoke({ id: actionIDs.clearOutput })}
                        title={$t("output.clear")}
                        aria-label={$t("output.clear")}
                    >
                        <Trash2 />
                    </Button>
                </div>
            </div>
        </Portal>
    {/if}
{/if}
