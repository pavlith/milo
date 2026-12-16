<script lang="ts">
    import { onMount } from "svelte";
    import { Input } from "@milo-platform/ui/input";
    import { Button } from "@milo-platform/ui/button";
    import { referenceProviderKey, parseReferenceProvider, type ReferenceProviderInfo } from "@milo-platform/plugin-ui/integrations";
    import type { DocumentClient } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, kind, choose, initialFile, disabled = false }: {
        client: DocumentClient; locale: Locale; kind: "file" | "image";
        choose: (uri: string, label: string) => boolean; initialFile?: File; disabled?: boolean;
    } = $props();
    let t = $derived(translator(locale));
    let providers = $state.raw<ReferenceProviderInfo[]>([]);
    let providerKey = $state("");
    let files = $state<FileList | null>();
    let selectedFile = $derived(files?.[0] ?? initialFile);
    let uploading = $state(false);
    let status = $state<"editorImportFailed" | "editorImportDetached">();
    let received = $state(0);
    let active: AbortController | undefined;
    let discovered = $state(false);
    onMount(() => {
        const scope = new AbortController();
        void client.referenceProviders(scope.signal).then(items => {
            if (scope.signal.aborted) return;
            discovered = true;
            providers = items.filter(item => item.operations.includes("file-import") &&
                (kind === "file" || item.operations.includes("media-read")));
            if (providers.length === 1) providerKey = referenceProviderKey(providers[0]);
        }).catch(() => { if (!scope.signal.aborted) status = "editorImportFailed"; });
        return () => { scope.abort(); active?.abort(); };
    });

    async function submit() {
        const file = selectedFile, provider = parseReferenceProvider(providerKey);
        if (!file || !provider || uploading || disabled) return;
        const request = new AbortController();
        active = request;
        uploading = true;
        status = undefined;
        received = 0;
        try {
            const match = await client.importFile(provider, kind, file, request.signal, value => { received = value; });
            if (!request.signal.aborted && !choose(match.uri, match.label)) status = "editorImportDetached";
        } catch { if (!request.signal.aborted) status = "editorImportFailed"; }
        finally { if (active === request) { active = undefined; uploading = false; } }
    }
</script>

{#if providers.length || status || initialFile}
    <section class="plugin-stack" aria-label={t("editorImportTitle")}>
        <strong>{t("editorImportTitle")}</strong>
        <small>{t("editorImportHint")}</small>
        {#if initialFile}<p class="selected-file">{initialFile.name}</p>{/if}
        {#if providers.length}
            <label>{t("editorImportProvider")}
                <select bind:value={providerKey} disabled={disabled || uploading}>
                    <option value="" disabled>{t("editorImportProvider")}</option>
                    {#each providers as provider (referenceProviderKey(provider))}
                        <option value={referenceProviderKey(provider)}>{provider.presentation?.title[locale] ?? provider.owner}</option>
                    {/each}
                </select>
            </label>
            {#if !initialFile}
                <label>{t("editorImportChoose")}
                    <Input type="file" bind:files accept={kind === "image" ? "image/png,image/jpeg,image/gif,image/webp,image/bmp" : undefined} disabled={disabled || uploading} />
                </label>
            {/if}
            <Button size="sm" disabled={disabled || uploading || !providerKey || !selectedFile} onclick={submit}>
                {uploading ? t("editorImportBusy") : t("editorImportSubmit")}
            </Button>
            {#if uploading && selectedFile}<progress aria-label={t("editorImportBusy")} max={Math.max(1, selectedFile.size)} value={received}></progress>{/if}
            {#if uploading}<Button variant="outline" size="sm" onclick={() => active?.abort()}>{t("cancel")}</Button>{/if}
        {/if}
        {#if initialFile && !providers.length && !status}<p role="status">{t(discovered ? "noResourceProviders" : "resourceLoading")}</p>{/if}
        {#if status}<p role="alert">{t(status)}</p>{/if}
    </section>
{/if}

<style>
    label { display: grid; gap: var(--milo-space-1); }
    select { min-width: 0; color: var(--foreground); background: var(--background); border: 1px solid var(--border); border-radius: var(--radius); padding: var(--milo-space-2); }
    small { color: var(--muted-foreground); }
    progress { width: 100%; }
    .selected-file { overflow-wrap: anywhere; }
</style>
