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

<div class="plugin-page plugin-stack" aria-label={t("transfers")}>
    {#if failed}<ErrorState message={failed} />{/if}
    {#if !jobs && !failed}<LoadingState message={t("loading")} />
    {:else if jobs?.length === 0}<EmptyState message={t("empty")} />
    {:else if jobs}
        <ListView items={jobs} keyOf={(job) => job.id}>
            {#snippet row(job)}
                <ListItem class="plugin-list-row">
                    <div class="job plugin-grow">
                        <strong>{job.name}</strong>
                        <small>{t(job.direction === "pdf" ? "preview" : job.direction)} · {t(job.state === "failed" ? "transferFailed" : job.state)}
                            {#if job.total > 0} · {sizeLabel(job.done, locale)} / {sizeLabel(job.total, locale)}{/if}
                        </small>
                        {#if job.state === "running" && job.total > 0}
                            <Progress max={job.total} value={Math.min(job.done, job.total)} aria-label={job.name} />
                        {/if}
                        {#if job.error}<span class="text-destructive">{errorLabel(new DriveError(job.error), t)}</span>{/if}
                    </div>
                    {#if job.state === "queued" || job.state === "running"}
                        <Button size="sm" variant="outline" onclick={() => command(job, "cancel")}>{t("cancel")}</Button>
                    {:else if job.state === "failed" && job.error !== "copyPartial" && job.direction !== "move"}
                        <Button size="sm" variant="outline" onclick={() => command(job, "retry")}>{t("retry")}</Button>
                    {/if}
                </ListItem>
            {/snippet}
        </ListView>
    {/if}
</div>

<style>
    .job { display: grid; gap: var(--milo-space-1); min-inline-size: 0; overflow-wrap: anywhere; }
</style>
