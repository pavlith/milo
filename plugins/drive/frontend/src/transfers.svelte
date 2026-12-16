<script lang="ts">
    import { PanelFeedback, OperationRow } from "@milo-platform/ui/panel";
    import { onMount } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { ListView } from "@milo-platform/view/list";
    import { sizeLabel } from "../../shared/client";
    import { type DesktopClient, type Transfer, DriveError } from "../../shared/desktop-client";
    import { errorLabel } from "../../shared/desktop-presentation";
    import { translator, type Locale } from "../../shared/i18n";

    let { client, locale }: { client: DesktopClient; locale: Locale } = $props();
    let t = $derived(translator(locale));
    let jobs = $state.raw<Transfer[]>();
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

<div class="milo-panel-body" aria-label={t("transfers")}>
    {#if failed}<PanelFeedback kind="error" class="pb-2" message={failed} />{/if}
    {#if !jobs && !failed}
        <PanelFeedback kind="loading" message={t("loading")} />
    {:else if jobs?.length === 0}
        <PanelFeedback kind="empty" message={t("empty")} />
    {:else if jobs}
        <ListView items={jobs} keyOf={(job) => job.id} class="divide-y">
            {#snippet row(job)}
                <OperationRow
                    progress={job.state === "running"
                        ? { label: job.name, max: job.total > 0 ? job.total : 100, value: job.total > 0 ? Math.min(job.done, job.total) : undefined }
                        : undefined}
                >
                    <p class="text-sm font-medium wrap-anywhere">{job.name}</p>
                    {#snippet metadata()}
                        <span>{t(job.direction === "pdf" ? "preview" : job.direction)}</span>
                        <span>{t(job.state === "failed" ? "transferFailed" : job.state)}</span>
                        {#if job.total > 0}
                            <span class="tabular-nums">{sizeLabel(job.done, locale)} / {sizeLabel(job.total, locale)}</span>
                        {/if}
                    {/snippet}
                    {#snippet details()}
                        {#if job.error}
                            <PanelFeedback kind="error" class="mt-1" message={errorLabel(new DriveError(job.error), t)} />
                        {/if}
                    {/snippet}
                    {#snippet actions()}
                        {#if job.state === "queued" || job.state === "running"}
                            <Button size="xs" variant="outline" onclick={() => command(job, "cancel")}>{t("cancel")}</Button>
                        {:else if job.state === "failed" && job.error !== "copyPartial" && job.direction !== "move"}
                            <Button size="xs" variant="outline" onclick={() => command(job, "retry")}>{t("retry")}</Button>
                        {/if}
                    {/snippet}
                </OperationRow>
            {/snippet}
        </ListView>
    {/if}
</div>
