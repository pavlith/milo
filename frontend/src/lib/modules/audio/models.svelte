<script lang="ts">
    import { untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { SettingsRow } from "@milo-platform/ui/settings";
    import { t, numberFormat } from "$lib/i18n";
    import { useSystemState } from "$lib/modules/system-state";
    import { audioAPI } from "$lib/platform/desktop/audio";
    import type { LocalEngines, ModelInfo } from "../../../../bindings/github.com/pavlith/milo/services/audio/models";
    import { refreshAudio } from "./state";

    let { engines, models, reload }: {
        engines: LocalEngines;
        models: readonly ModelInfo[];
        reload: () => Promise<void>;
    } = $props();
    const { taskAPI, tasks } = useSystemState();
    const active = $derived($tasks.status === "ready" ? ($tasks.value.active ?? []) : []);
    const completedRuns = $derived($tasks.status === "ready"
        ? ($tasks.value.completed ?? []).filter(task => task.owner === "audio").map(task => task.run).join()
        : "");
    const megabytes = $derived($numberFormat({ maximumFractionDigits: 1 }));
    const percentage = $derived($numberFormat({ style: "percent", maximumFractionDigits: 0 }));
    let requested = $state<{ model: ModelInfo; remove: boolean }>();
    let dialog: ConfirmDialog;
    let observedRuns = "";
    let cancelError = $state(false);

    $effect(() => {
        if (completedRuns === observedRuns) return;
        observedRuns = completedRuns;
        void untrack(reload);
    });

    function show(model: ModelInfo, remove: boolean, origin: HTMLElement) {
        requested = { model, remove };
        dialog.show(origin);
    }

    async function apply() {
        if (!requested) return;
        if (requested.remove) await audioAPI.removeModel(requested.model.ID);
        else await audioAPI.downloadModel(requested.model.ID);
        await reload();
        await refreshAudio();
    }

    const displaySize = (model: ModelInfo) => megabytes.format(model.Bytes / 1024 ** 2) + " MiB";

    async function cancel(id: string, run: number) {
        cancelError = false;
        try { await (await taskAPI()).Cancel(id, run); }
        catch { cancelError = true; }
    }
</script>

{#if !engines.Supported}
    <p class="text-sm text-muted-foreground">{$t("audio.localUnsupported")}</p>
{:else}
    {#if !engines.Whisper || !engines.FFmpeg}
        <p class="text-sm text-muted-foreground">{$t("audio.whisperInstall")}</p>
    {/if}
    {#each models as model (model.ID)}
        {@const task = active.find(task => task.id === "audio.model-" + model.ID)}
        <SettingsRow>
            <div>
                <p class="text-sm font-medium">Whisper {model.ID}</p>
                <p class="text-xs text-muted-foreground">
                    {displaySize(model)} · {$t("audio.model." + model.Status)}
                </p>
                {#if task}
                    <progress class="w-full" max="1" value={task.progress ?? undefined}
                        aria-label={$t("audio.downloadProgress", model.ID)}></progress>
                    <p class="text-xs">{task.progress == null ? $t("task.working") : percentage.format(task.progress)}</p>
                {/if}
            </div>
            {#snippet actions()}
                {#if task}
                    <Button type="button" size="sm" variant="outline" disabled={task.cancellationRequested}
                        onclick={() => void cancel(task.id, task.run)}>{$t("system.cancel")}</Button>
                {:else if model.Status === "missing"}
                    <Button type="button" size="sm" variant="outline" onclick={(event: MouseEvent & { currentTarget: HTMLButtonElement }) => show(model, false, event.currentTarget)}>{$t("audio.download")}</Button>
                {:else if model.Status === "installed" || model.Status === "invalid"}
                    <Button type="button" size="sm" variant="outline" onclick={(event: MouseEvent & { currentTarget: HTMLButtonElement }) => show(model, true, event.currentTarget)}>{$t("audio.deleteModel")}</Button>
                {/if}
            {/snippet}
        </SettingsRow>
    {/each}
{/if}
{#if cancelError}<InlineStatus tone="error" message={$t("audio.modelError")} />{/if}
<ConfirmDialog bind:this={dialog}
    title={$t(requested?.remove ? "audio.deleteModel" : "audio.download")}
    description={requested ? $t(requested.remove ? "audio.deleteConsent" : "audio.downloadConsent",
        requested.model.ID, displaySize(requested.model)) : undefined}
    confirmLabel={$t(requested?.remove ? "audio.deleteModel" : "audio.download")} cancelLabel={$t("system.cancel")}
    errorMessage={$t("audio.modelError")} destructive={requested?.remove} confirm={apply} />
