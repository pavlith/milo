<script lang="ts">
    import { onMount } from "svelte";
    import { SettingsContent, SettingsGroup, SettingsChoice } from "@milo-platform/ui/settings";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { Button } from "@milo-platform/ui/button";
    import LabelSettings from "./label-settings.svelte";
    import CatalogSettings from "./catalog-settings.svelte";
    import type { TaskClient } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, mobile = false, section, onChanged }: {
        client: TaskClient; locale: Locale; mobile?: boolean; section?: string; onChanged?: () => void;
    } = $props();
    const t = $derived(translator(locale));
    const layouts = ["list", "board"] as const;
    let layout = $state<"list" | "board">("list");
    let loaded = $state(false);
    let busy = $state(false);
    let loadFailed = $state(false);
    let retryLayout = $state<"list" | "board">();
    const scope = new AbortController();
    async function load() {
        busy = true;
        loadFailed = false;
        try {
            const result = await client.preferences(scope.signal);
            if (!scope.signal.aborted) { layout = result.layout; loaded = true; }
        } catch { if (!scope.signal.aborted) loadFailed = true; }
        finally { if (!scope.signal.aborted) busy = false; }
    }
    async function save(next: "list" | "board") {
        if (busy) return;
        busy = true;
        retryLayout = undefined;
        try {
            const result = await client.setPreferences(next);
            if (!scope.signal.aborted) { layout = result.layout; onChanged?.(); }
        } catch { if (!scope.signal.aborted) retryLayout = next; }
        finally { if (!scope.signal.aborted) busy = false; }
    }
    onMount(() => { void load(); return () => scope.abort(); });
</script>

<SettingsContent {mobile}>
    <SettingsGroup title={t("displaySettings")} focusOnMount={section === "display"}>
        {#if loadFailed}
            <ErrorState message={t("settingsFailed")}>
                {#snippet retry()}<Button variant="outline" disabled={busy} onclick={load}>{t("retry")}</Button>{/snippet}
            </ErrorState>
        {/if}
        {#if loaded}
            <SettingsChoice label={t("defaultView")} description={t("defaultViewHelp")} value={layout} disabled={busy}
                options={layouts.map(value => ({ value, label: t(value) }))} change={save}>
                {#snippet feedback()}
                    {#if retryLayout}
                        {@const next = retryLayout}
                        <ErrorState message={t("settingsSaveFailed")}>
                            {#snippet retry()}<Button variant="outline" size="sm" onclick={() => save(next)}>{t("retry")}</Button>{/snippet}
                        </ErrorState>
                    {:else if busy}
                        <InlineStatus message={t("savingSettings")} />
                    {/if}
                {/snippet}
            </SettingsChoice>
        {:else if busy}
            <LoadingState message={t("loading")} />
        {/if}
    </SettingsGroup>
    {#if !mobile}
        <CatalogSettings {client} {locale} {section} {onChanged} />
        <LabelSettings {client} {locale} {onChanged} focusOnMount={section === "labels"} />
    {/if}
</SettingsContent>
