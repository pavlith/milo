<script lang="ts">
    import { PanelFeedback, PanelToolbar, PanelFilter, PanelAction, OperationStatus } from "@milo-platform/ui/panel";
    import { Progress } from "@milo-platform/ui/progress";
    import { onMount } from "svelte";
    import { RotateCcw, X } from "@lucide/svelte";
    import { DataTable, type TableColumn } from "@milo-platform/view/table";
    import { sizeLabel } from "../../shared/client";
    import { type DesktopClient, type Transfer, DriveError } from "../../shared/desktop-client";
    import { errorLabel } from "../../shared/desktop-presentation";
    import { translator, type Locale } from "../../shared/i18n";

    let { client, locale }: { client: DesktopClient; locale: Locale } = $props();
    let t = $derived(translator(locale));
    let jobs = $state.raw<Transfer[]>();
    const statuses = ["queued", "running", "completed", "failed", "cancelled"] as const;
    let filter = $state<Transfer["state"] | "">("");
    let matching = $derived(jobs?.filter((job) => !filter || job.state === filter));
    let columns = $derived<TableColumn[]>([
        { id: "name", title: t("name") },
        { id: "type", title: t("type"), width: "7rem" },
        { id: "status", title: t("transferStatus"), width: "8rem" },
        { id: "progress", title: t("transferProgress"), width: "9rem" },
    ]);
    let failed = $state("");
    let pending = false;
    const lifetime = new AbortController();

    async function refresh() {
        if (pending) return;
        pending = true;
        try { jobs = await client.transfers(lifetime.signal); failed = ""; }
        catch (error) { if (!lifetime.signal.aborted) failed = errorLabel(error, t); }
        finally { pending = false; }
    }
    async function command(job: Transfer, action: "cancel" | "retry") {
        try { await client.transferCommand(job.id, action); await refresh(); }
        catch (error) { failed = errorLabel(error, t); }
    }
    onMount(() => {
        void refresh();
        const timer = setInterval(() => { if (!document.hidden) void refresh(); }, 750);
        return () => { lifetime.abort(); clearInterval(timer); };
    });
</script>

<div class="flex h-dvh flex-col">
    <div class="milo-panel-toolbar-surface shrink-0">
        <PanelToolbar label={t("transferStatus")}>
            <PanelFilter bind:value={filter} label={t("transferStatus")}>
                <option value="">{t("allTransferStatuses")}</option>
                {#each statuses as status (status)}
                    <option value={status}>{t(status === "failed" ? "transferFailed" : status)}</option>
                {/each}
            </PanelFilter>
        </PanelToolbar>
    </div>
    {#if failed}<PanelFeedback kind="error" inset message={failed} />{/if}
    {#if !jobs && !failed}
        <PanelFeedback kind="loading" inset message={t("loading")} />
    {:else if jobs?.length === 0}
        <PanelFeedback kind="empty" inset message={t("empty")} />
    {:else if matching?.length === 0}
        <PanelFeedback kind="empty" inset message={t("noMatchingTransfers")} />
    {:else if matching}
        <DataTable
            items={matching}
            {columns}
            keyOf={(job) => job.id}
            actions={{ label: t("actions"), render: transferActions }}
            aria-label={t("transfers")}
            minWidth="38rem"
            sticky
            variant="panel"
        >
            {#snippet cell(job, column)}
                {#if column.id === "name"}
                    <p class="font-medium">{job.name}</p>
                    {#if job.error}
                        <PanelFeedback kind="error" message={errorLabel(new DriveError(job.error), t)} />
                    {/if}
                {:else if column.id === "type"}
                    {t(job.direction === "pdf" ? "preview" : job.direction)}
                {:else if column.id === "status"}
                    <OperationStatus state={job.state} label={t(job.state === "failed" ? "transferFailed" : job.state)} />
                {:else}
                    {#if job.total > 0}
                        <span class="text-muted-foreground tabular-nums">{sizeLabel(job.done, locale)} / {sizeLabel(job.total, locale)}</span>
                    {/if}
                    {#if job.state === "running"}
                        <Progress
                            aria-label={job.name}
                            max={job.total > 0 ? job.total : 100}
                            value={job.total > 0 ? Math.min(job.done, job.total) : undefined}
                            indeterminate={job.total <= 0}
                        />
                    {/if}
                {/if}
            {/snippet}
        </DataTable>
    {/if}
</div>

{#snippet transferActions(job: Transfer)}
    {#if job.state === "queued" || job.state === "running"}
        <PanelAction label={t("cancel")} onclick={() => command(job, "cancel")}>
            <X aria-hidden="true" data-icon="inline-start" />
        </PanelAction>
    {:else if job.state === "failed" && job.error !== "copyPartial" && job.direction !== "move"}
        <PanelAction label={t("retry")} onclick={() => command(job, "retry")}>
            <RotateCcw aria-hidden="true" data-icon="inline-start" />
        </PanelAction>
    {/if}
{/snippet}
