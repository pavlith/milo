<script lang="ts">
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { Button } from "@milo-platform/ui/button";
    import Directory from "./cloud-browser.svelte";
    import CloudFile from "./cloud-file.svelte";
    import LocalFile from "../../shared/file-view.svelte";
    import type { Entry } from "../../shared/client";
    import { isCloud, rootFor, type Bridge, type DesktopClient } from "../../shared/desktop-client";
    import { errorLabel, resourceKey } from "../../shared/desktop-presentation";
    import { translator, type Locale } from "../../shared/i18n";

    let { bridge, client, locale, resource }: { bridge: Bridge; client: DesktopClient; locale: Locale; resource: string } = $props();
    let t = $derived(translator(locale));
    let entry = $state.raw<Entry>();
    let failed = $state("");
    let generation = 0;

    async function load(id: string, signal?: AbortSignal) {
        const request = ++generation;
        failed = "";
        try {
            const result = await client.entry(id, signal);
            if (request !== generation || signal?.aborted) return;
            entry = result;
            client.title(result.name, result.kind === "file" ? "file" : "folder");
        } catch (error) {
            if (request !== generation || signal?.aborted) return;
            entry = undefined;
            failed = errorLabel(error, t);
        }
    }
    $effect(() => {
        const id = resource;
        entry = undefined;
        failed = "";
        if (resourceKey(id)) return;
        const scope = new AbortController();
        void load(id, scope.signal);
        return () => { generation++; scope.abort(); };
    });
</script>

{#if resourceKey(resource) || (entry?.id === resource && entry.kind === "folder")}
    <Directory {bridge} {locale} {resource} columnStorage={bridge.columnStorage} />
{:else if entry?.id === resource && entry.kind === "file"}
    {#if isCloud(resource)}
        <CloudFile {client} {locale} {entry} />
    {:else}
        <LocalFile client={client.local} {locale} {entry} reload={() => load(resource)} />
    {/if}
{:else if failed}
    <section class="plugin-page plugin-stack">
        <ErrorState message={failed} />
        <Button variant="outline" onclick={() => load(resource)}>{t("retry")}</Button>
        <Button variant="outline" onclick={() => client.open(rootFor(resource))}>{t("home")}</Button>
    </section>
{:else}
    <LoadingState class="plugin-page" message={t("loading")} />
{/if}
