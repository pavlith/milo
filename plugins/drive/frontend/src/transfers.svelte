<script lang="ts">
    import { onMount } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { Progress } from "@milo-platform/ui/progress";
    import { ListItem, ListView } from "@milo-platform/view/list";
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

<div class="min-w-0 px-3 py-2 text-xs" aria-label={t("transfers")}>
    {#if failed}<ErrorState class="pb-2" message={failed} />{/if}
    {#if !jobs && !failed}
        <LoadingState message={t("loading")} />
    {:else if jobs?.length === 0}
        <EmptyState class="text-muted-foreground" role="status" message={t("empty")} />
    {:else if jobs}
        <ListView items={jobs} keyOf={(job) => job.id} class="divide-y">
            {#snippet row(job)}
                <ListItem class="flex flex-col gap-1.5 py-2">
                    <div class="flex flex-wrap items-start justify-between gap-x-3 gap-y-1">
                        <div class="min-w-0 flex-1">
                            <p class="text-sm font-medium wrap-anywhere">{job.name}</p>
                            <div class="text-muted-foreground flex flex-wrap gap-x-2">
                                <span>{t(job.direction === "pdf" ? "preview" : job.direction)}</span>
                                <span>{t(job.state === "failed" ? "transferFailed" : job.state)}</span>
                                {#if job.total > 0}
                                    <span class="tabular-nums">{sizeLabel(job.done, locale)} / {sizeLabel(job.total, locale)}</span>
                                {/if}
                            </div>
                            {#if job.error}
                                <ErrorState class="mt-1 wrap-anywhere" message={errorLabel(new DriveError(job.error), t)} />
                            {/if}
                        </div>
                        {#if job.state === "queued" || job.state === "running"}
                            <Button size="xs" variant="outline" onclick={() => command(job, "cancel")}>{t("cancel")}</Button>
                        {:else if job.state === "failed" && job.error !== "copyPartial" && job.direction !== "move"}
                            <Button size="xs" variant="outline" onclick={() => command(job, "retry")}>{t("retry")}</Button>
                        {/if}
                    </div>
                    {#if job.state === "running"}
                        <Progress
                            class="h-1"
                            max={job.total > 0 ? job.total : 100}
                            value={job.total > 0 ? Math.min(job.done, job.total) : undefined}
                            indeterminate={job.total <= 0}
                            aria-label={job.name}
                        />
                    {/if}
                </ListItem>
            {/snippet}
        </ListView>
    {/if}
</div>
