<script lang="ts">
    import { PanelFeedback, PanelToolbar, PanelFilter, PanelAction } from "@milo-platform/ui/panel";
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { SearchInput } from "@milo-platform/ui/search-input";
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
    import type { Record as LogRecord, Snapshot } from "../../../../bindings/github.com/pavlith/milo/services/logger/models";
    import type { ProjectionState } from "../projection";
    import { useSystemState } from "$lib/modules/system-state";
    const { output } = useSystemState();

    let { toolbar, visible }: PanelProps = $props();
    const actionRegistry = useActions();
    let level = $state<LogLevel>("");
    let owner = $state("");
    let query = $state("");
    let following = $state(true);
    let error = $state("");
    let list = $state<HTMLDivElement>();
    let listHeight = $state(0);
    let listWidth = $state(0);
    let scrollTop = 0;
    let positionedList: HTMLDivElement | undefined;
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
        $actionRegistry;
        return !!actionRegistry.lookup(actionIDs.clearOutput);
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
        if (!visible || snapshot.status !== "ready" || !list) return;
        const viewport = list;
        listHeight;
        listWidth;
        matching;
        const follow = following;
        const frame = requestAnimationFrame(() => {
            viewport.scrollTop = follow ? viewport.scrollHeight : scrollTop;
            positionedList = viewport;
        });
        return () => cancelAnimationFrame(frame);
    });

    function onScroll(event: Event & { currentTarget: HTMLDivElement }) {
        if (!visible || snapshot.status !== "ready") return;
        if (event.currentTarget !== positionedList) return;
        scrollTop = event.currentTarget.scrollTop;
        following = atLogBottom(event.currentTarget);
    }

    function scrollToBottom() {
        following = true;
        if (list) {
            list.scrollTop = list.scrollHeight;
            positionedList = list;
        }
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
        { id: "time", title: $t("output.column.time"), width: "8rem" },
        { id: "level", title: $t("output.column.level"), width: "5rem", align: "center" },
        { id: "message", title: $t("output.column.message") },
    ]);
</script>

{#if visible}
    <div class="flex h-full min-h-0 flex-col">
        {#if error}<PanelFeedback kind="error" inset message={error} />{/if}
        <!-- svelte-ignore a11y_no_noninteractive_tabindex (keyboard access to the named scroll region) -->
        <div
            bind:this={list}
            bind:clientHeight={listHeight}
            bind:clientWidth={listWidth}
            onscroll={onScroll}
            class="min-h-0 flex-1 overflow-auto [overflow-anchor:none]"
            role="region"
            tabindex="0"
            aria-label={$t("output.title")}
        >
            {#if snapshot.status === "loading"}
                <PanelFeedback kind="loading" inset message={$t("system.loading")} />
            {:else if snapshot.status === "error"}
                <PanelFeedback kind="error" inset message={$t(snapshot.error)} />
            {:else if !matching.length}
                <PanelFeedback kind="empty" inset message={$t(records.length ? "output.empty" : "output.noLogs")} />
            {:else}
                <DataTable
                    items={matching}
                    {columns}
                    scroll={false}
                    sticky
                    variant="panel"
                    keyOf={(record) => record.id}
                    selected={(record) => selected.has(record.id)}
                    selection={{ label: $t("output.column.select"), render: selectRecord, header: selectionHeading, width: "4rem" }}
                    class="table-fixed"
                    minWidth="24rem"
                    aria-label={$t("output.title")}
                >
                    {#snippet cell(record, column)}
                        {#if column.id === "time"}
                            <time datetime={record.time} title={record.time} class="font-mono text-muted-foreground tabular-nums">
                                {logTime(record)}
                            </time>
                        {:else if column.id === "level"}
                            <span class="inline-block min-w-[5ch] rounded-sm px-1 font-mono font-semibold uppercase {severityClass(record.level)}">
                                {record.level}
                            </span>
                        {:else}
                            {@const fields = fieldsText(record)}
                            <div class="font-mono whitespace-pre-wrap">
                                <span class="me-2 text-muted-foreground">{record.owner}</span>{record.message}
                                {#if fields}<span class="ms-2 text-muted-foreground">{fields}</span>{/if}
                            </div>
                        {/if}
                    {/snippet}
                </DataTable>
            {/if}
        </div>
    </div>

    {#if toolbar}
        <Portal to={toolbar}>
            <PanelToolbar label={$t("output.title")}>
                <PanelFilter label={$t("output.level")} bind:value={level}>
                    <option value="">{$t("output.allLevels")}</option>
                    {#each levels as item (item)}
                        <option value={item}>{$t("settings.option." + item)}</option>
                    {/each}
                </PanelFilter>
                <PanelFilter label={$t("output.owner")} bind:value={owner}>
                    <option value="">{$t("output.allOwners")}</option>
                    {#if owner && !owners.includes(owner)}<option value={owner}>{owner}</option>{/if}
                    {#each owners as item (item)}<option value={item}>{item}</option>{/each}
                </PanelFilter>
                <div class="milo-panel-search">
                    <SearchInput
                        value={query}
                        change={(value) => (query = value)}
                        label={$t("output.filter")}
                        clearLabel={$t("output.clearFilter")}
                        maxlength={null}
                        class="milo-panel-field"
                    />
                </div>
                {#snippet actions()}
                    <PanelAction
                        iconOnly
                        label={$t("output.scrollToBottom")}
                        class={!following ? "bg-selection text-selection-foreground" : undefined}
                        disabled={!matching.length}
                        onclick={scrollToBottom}
                    >
                        <ArrowDownToLine />
                    </PanelAction>
                    <PanelAction
                        iconOnly
                        label={$t("output.copy")}
                        disabled={!matching.length}
                        onclick={copy}
                    >
                        <Copy />
                    </PanelAction>
                    <PanelAction
                        iconOnly
                        label={$t("output.clear")}
                        disabled={!records.length || !canClear}
                        onclick={() => void actionRegistry.invoke({ id: actionIDs.clearOutput })}
                    >
                        <Trash2 />
                    </PanelAction>
                {/snippet}
            </PanelToolbar>
        </Portal>
    {/if}
{/if}

{#snippet selectionHeading()}{$t("output.column.select")}{/snippet}

{#snippet selectRecord(record: LogRecord)}
    <Checkbox
        checked={selected.has(record.id)}
        aria-label={$t("output.select", record.id)}
        onchange={(event) => event.currentTarget.checked ? selected.add(record.id) : selected.delete(record.id)}
    />
{/snippet}
