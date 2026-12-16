<script lang="ts">
    import { onMount } from "svelte";
    import { SettingsContent, SettingsGroup, SettingsChoice } from "@milo-platform/ui/settings";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { Button } from "@milo-platform/ui/button";
    import LabelSettings from "./label-settings.svelte";
    import CatalogSettings from "./catalog-settings.svelte";
    import type { TaskClient } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, mobile = false, onChanged }: {
        client: TaskClient; locale: Locale; mobile?: boolean; onChanged?: () => void;
    } = $props();
    const t = $derived(translator(locale));
    const layouts = ["list", "board"] as const;
    let layout = $state<"list" | "board">("list");
    let loaded = $state(false);
    let busy = $state(false);
    let failed = $state(false);
    const scope = new AbortController();
    async function load() {
        busy = true;
        failed = false;
        try {
            const result = await client.preferences(scope.signal);
            if (!scope.signal.aborted) { layout = result.layout; loaded = true; }
        } catch { if (!scope.signal.aborted) failed = true; }
        finally { if (!scope.signal.aborted) busy = false; }
    }
    async function save(next: "list" | "board") {
        if (busy) return;
        busy = true;
        failed = false;
        try {
            const result = await client.setPreferences(next);
            if (!scope.signal.aborted) { layout = result.layout; onChanged?.(); }
        } catch { if (!scope.signal.aborted) failed = true; }
        finally { if (!scope.signal.aborted) busy = false; }
    }
    onMount(() => { void load(); return () => scope.abort(); });
</script>

<SettingsContent {mobile}>
    <SettingsGroup title={t("displaySettings")}>
        {#if failed}
            <ErrorState message={t("settingsFailed")}>
                {#snippet retry()}<Button variant="outline" disabled={busy} onclick={load}>{t("retry")}</Button>{/snippet}
            </ErrorState>
        {/if}
        {#if loaded}
            <SettingsChoice label={t("defaultView")} description={t("defaultViewHelp")} value={layout} disabled={busy}
                options={layouts.map(value => ({ value, label: t(value) }))} change={save} />
        {:else if busy}
            <LoadingState message={t("loading")} />
        {/if}
    </SettingsGroup>
    {#if !mobile}<CatalogSettings {client} {locale} {onChanged} /><LabelSettings {client} {locale} {onChanged} />{/if}
</SettingsContent>
