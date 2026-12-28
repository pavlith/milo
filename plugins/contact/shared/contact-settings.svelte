<script lang="ts">
    import { onMount } from "svelte";
    import { SettingsContent, SettingsGroup, SettingsRow } from "@milo-platform/ui/settings";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { Button } from "@milo-platform/ui/button";
    import { newID, type ContactClient } from "./client";
    import CardDAVSettings from "./carddav-settings.svelte";
    import { translator, type Locale } from "./i18n";

    let { client, locale, mobile = false, section, onChanged, onStatus, saveVCard }: {
        client: ContactClient; locale: Locale; mobile?: boolean; section?: string; onChanged?: () => void;
        onStatus?: (dirty: boolean, saving: boolean) => void;
        saveVCard?: (token: string, signal: AbortSignal) => Promise<boolean>;
    } = $props();
    const t = $derived(translator(locale));
    const scope = new AbortController();
    let picker = $state<HTMLInputElement | null>(null);
    let token = "";
    let count = $state(0);
    type Transfer = "preview" | "import" | "export";
    let active = $state<Transfer>();
    let failure = $state<{ transfer: Transfer; retry: () => void }>();
    const busy = $derived(!!active);
    let accountDirty = $state(false);
    let accountSaving = $state(false);
    $effect(() => onStatus?.(accountDirty || count > 0, accountSaving || active === "import"));
    let imported = $state(false);
    let exported = $state(false);
    let filename = $state("");
    async function cancel() {
        const previous = token;
        token = ""; count = 0; filename = "";
        if (previous) await client.vcardImport({ command: "cancel", token: previous }).catch(() => {});
    }
    onMount(() => () => { scope.abort(); void cancel(); });

    async function read(file?: File) {
        if (!file || busy) return;
        active = "preview"; failure = undefined; imported = false;
        try {
            await cancel();
            if (file.size === 0 || file.size > 4 * 1024 * 1024) throw new Error("file size");
            const bytes = new Uint8Array(await file.arrayBuffer());
            scope.signal.throwIfAborted();
            token = newID();
            await client.vcardImport({ command: "begin", token }, scope.signal);
            for (let offset = 0; offset < bytes.length;) {
                const end = Math.min(offset + 4096, bytes.length);
                const result = await client.vcardImport({ command: "write", token, offset,
                    data: btoa(String.fromCharCode(...bytes.subarray(offset, end))) }, scope.signal);
                if (result.next !== end) throw new Error("invalid upload offset");
                offset = end;
            }
            const result = await client.vcardImport({ command: "preview", token }, scope.signal);
            count = result.count; filename = file.name;
        } catch { if (!scope.signal.aborted) { failure = { transfer: "preview", retry: () => void read(file) }; await cancel(); } }
        finally { if (!scope.signal.aborted) active = undefined; }
    }
    async function commit() {
        if (!token || !count || busy) return;
        active = "import"; failure = undefined;
        try {
            await client.vcardImport({ command: "commit", token }, scope.signal);
            token = ""; count = 0; filename = ""; imported = true; onChanged?.();
        } catch { if (!scope.signal.aborted) failure = { transfer: "import", retry: commit }; }
        finally { if (!scope.signal.aborted) active = undefined; }
    }
    async function exportContacts() {
        if (!saveVCard || busy) return;
        active = "export"; failure = undefined; exported = false;
        try {
            const result = await client.prepareVCard(scope.signal);
            exported = await saveVCard(result.token, scope.signal);
        } catch { if (!scope.signal.aborted) failure = { transfer: "export", retry: exportContacts }; }
        finally { if (!scope.signal.aborted) active = undefined; }
    }
</script>

<SettingsContent {mobile} focus={section?.startsWith("vcard-") ? section : undefined}>
    {#if !mobile}<CardDAVSettings onStatus={(dirty, saving) => { accountDirty = dirty; accountSaving = saving; }} {client} {locale} {onChanged} focusOnMount={section === "carddav"} />{/if}
    <SettingsGroup title={t("vcardTitle")} description={t("vcardHelp")} focusOnMount={section === "vcard"}>
        <SettingsRow fieldID="vcard-import">
            <strong>{t("vcardImport")}</strong>
            <p class="milo-settings-description">{t("vcardImportHelp")}</p>
            <input type="file" accept=".vcf,text/vcard,text/x-vcard" hidden bind:this={picker}
                onchange={(event) => { const file = event.currentTarget.files?.[0]; event.currentTarget.value = ""; void read(file); }} />
            {#if !mobile}
                {@render transferFeedback("preview")}
                {#if imported}<InlineStatus message={t("vcardImported")} />{/if}
            {/if}
            {#snippet actions()}
                <Button variant="outline" disabled={busy || !picker} onclick={() => picker?.click()}>{t("vcardChoose")}</Button>
            {/snippet}
        </SettingsRow>
        {#if count}
            <SettingsRow>
                <strong>{filename}</strong>
                <p>{t("vcardCount")}: {count}</p>
                <p class="milo-settings-description">{t("vcardNoOverwrite")}</p>
                {#if !mobile}{@render transferFeedback("import")}{/if}
                {#snippet actions()}
                    <Button variant="outline" disabled={busy} onclick={() => { failure = undefined; void cancel(); }}>{t("cancel")}</Button>
                    <Button disabled={busy} onclick={commit}>{t("vcardImport")}</Button>
                {/snippet}
            </SettingsRow>
        {/if}
        {#if saveVCard}
            <SettingsRow fieldID="vcard-export">
                <strong>{t("vcardExport")}</strong>
                <p class="milo-settings-description">{t("vcardExportHelp")}</p>
                {#if !mobile}
                    {@render transferFeedback("export")}
                    {#if exported}<InlineStatus message={t("vcardExported")} />{/if}
                {/if}
                {#snippet actions()}<Button variant="outline" disabled={busy} onclick={exportContacts}>{t("vcardExport")}</Button>{/snippet}
            </SettingsRow>
        {/if}
        {#if mobile}
            {#if busy}<InlineStatus message={t("loading")} />{/if}
            {#if failure}<ErrorState message={t("vcardFailed")} />{/if}
            {#if imported}<InlineStatus message={t("vcardImported")} />{/if}
            {#if exported}<InlineStatus message={t("vcardExported")} />{/if}
        {/if}
    </SettingsGroup>
</SettingsContent>

{#snippet transferFeedback(transfer: Transfer)}
    {#if active === transfer}<InlineStatus message={t("loading")} />{/if}
    {#if failure?.transfer === transfer}
        <ErrorState message={t("vcardFailed")}>
            {#snippet retry()}<Button size="sm" variant="outline" disabled={busy} onclick={failure?.retry}>{t("retry")}</Button>{/snippet}
        </ErrorState>
    {/if}
{/snippet}
