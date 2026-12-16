<script lang="ts">
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { ContentHeader } from "@milo-platform/ui/section";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Input } from "@milo-platform/ui/input";
    import { SectionHeader } from "@milo-platform/ui/section";
    import { Progress } from "@milo-platform/ui/progress";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { ListView, ListItem } from "@milo-platform/view/list";
    import { onMount } from "svelte";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { PageStatus } from "@milo-platform/view/page-status";
    import { Button } from "@milo-platform/ui/button";
    import { paged } from "@milo-platform/view/pagination";
    import { sizeLabel, maxBytes, type DriveClient, type Entry, type Version } from "./client";
    import { translator, type Locale } from "./i18n";

    type Copy = { name: string; mediaType: string; bytes: Uint8Array<ArrayBuffer> };
    let { client, locale, entry, mobile = false, reload, saveCopy, shareCopy }: {
        client: DriveClient; locale: Locale; entry: Entry; mobile?: boolean; reload: () => Promise<void>;
        saveCopy?: (copy: Copy, signal: AbortSignal) => Promise<void>;
        shareCopy?: (copy: Copy, signal: AbortSignal) => Promise<void>;
    } = $props();
    let t = $derived(translator(locale));
    const lifetime = new AbortController();
    let selected = $state.raw<Version>();
    let version = $derived(selected ?? { version: entry.version, size: entry.size, mime: entry.mime, created: entry.updated });
    const changes = paged((before, signal) => client.versions(entry.id, before, signal), 0, (item: Version) => item.version);
    let response = $state.raw<Copy>();
    let loading = $state(false);
    let replacing = $state(false);
    let progress = $state(0);
    let failure = $state<"actionFailed" | "tooLarge">();
    let preview = $state<"text" | "image">();
    let image = $state("");
    let text = $state("");
    let canPreview = $derived(version.size <= 1024 * 1024 &&
        (version.mime.startsWith("text/") || ["image/png", "image/jpeg", "image/gif", "image/webp"].includes(version.mime)));

    $effect(() => {
        entry.version;
        void changes.refresh();
        return () => changes.invalidate(true);
    });

    onMount(() => () => lifetime.abort());

    function select(item: Version) {
        selected = item.version === entry.version ? undefined : item;
        response = undefined;
        preview = undefined;
        failure = undefined;
    }
    async function bytes() {
        const { version: requested, size, mime } = version;
        const data = await client.read(entry.id, requested, size, lifetime.signal);
        return { name: entry.name, mediaType: mime, bytes: data };
    }
    async function run(operation: () => Promise<void>) {
        if (loading || replacing) return;
        loading = true;
        failure = undefined;
        try { await operation(); }
        catch (error) {
            if (!lifetime.signal.aborted && !(error instanceof DOMException && error.name === "AbortError")) failure = "actionFailed";
        } finally { loading = false; }
    }
    async function showPreview() {
        await run(async () => {
            const result = await bytes();
            if (result.mediaType.startsWith("text/")) {
                text = new TextDecoder().decode(result.bytes);
                preview = "text";
            } else {
                let binary = "";
                for (let offset = 0; offset < result.bytes.length; offset += 4096)
                    binary += String.fromCharCode(...result.bytes.subarray(offset, offset + 4096));
                image = "data:" + result.mediaType + ";base64," + btoa(binary);
                preview = "image";
            }
        });
    }
    async function replace(file: File) {
        if (loading || replacing) return;
        if (file.size > maxBytes) { failure = "tooLarge"; return; }
        replacing = true;
        failure = undefined;
        progress = 0;
        try {
            await client.upload(file, entry.parent, entry, lifetime.signal, (fraction) => { progress = fraction; });
            selected = undefined;
            response = undefined;
            preview = undefined;
            await reload();
        } catch { if (!lifetime.signal.aborted) failure = "actionFailed"; }
        finally { replacing = false; }
    }
</script>

<section class={["plugin-page plugin-stack", mobile && "plugin-mobile"]} aria-label={entry.name}>
    {#if mobile}
        <Toolbar aria-label={entry.name}>
            {@render back()}
            <strong class="plugin-grow">{entry.name}</strong>
            {@render versionSummary()}
        </Toolbar>
    {:else}
        <ContentHeader label={entry.name} summary={versionSummary} actions={back} />
    {/if}
    <Toolbar aria-label={t("actions")} busy={loading || replacing}>
        <FormField label={t("replace")} disabled={loading || replacing}>
            {#snippet children(control)}<Input {...control} type="file" onchange={(event) => {
                const file = event.currentTarget.files?.[0];
                event.currentTarget.value = "";
                if (file) void replace(file);
            }} />{/snippet}
        </FormField>
        {#if canPreview}<Button variant="outline" disabled={loading || replacing} onclick={showPreview}>{t("preview")}</Button>{/if}
        {#if client.exportDrive}
            <Button variant="outline" disabled={loading || replacing} onclick={() => run(async () => { await client.exportDrive?.(entry.id, version.version, lifetime.signal); })}>{t("export")}</Button>
        {:else if saveCopy || shareCopy}
            {#if response}
                {@const copy = response}
                {#if saveCopy}<Button variant="outline" onclick={() => run(() => saveCopy(copy, lifetime.signal))}>{t("export")}</Button>{/if}
                {#if shareCopy}<Button variant="outline" onclick={() => run(() => shareCopy(copy, lifetime.signal))}>{t("share")}</Button>{/if}
            {:else}
                <Button variant="outline" disabled={loading || replacing} onclick={() => run(async () => { response = await bytes(); })}>{t("prepareExport")}</Button>
            {/if}
        {:else}<small>{t("exportUnavailable")}</small>{/if}
        {#if selected}
            <Button variant="outline" disabled={loading || replacing} onclick={() => run(async () => {
                if (!selected) return;
                await client.restore(entry, selected.version);
                selected = undefined;
                response = undefined;
                preview = undefined;
                await reload();
            })}>{t("restore")}</Button>
        {/if}
    </Toolbar>
    {#if failure}<ErrorState message={t(failure)} />{/if}
    {#if replacing}<Progress max={1} value={progress} aria-label={t("transfer")} />{/if}
    {#if loading}<LoadingState message={t("prepare")} />{/if}
    {#if preview === "text"}<div class="drive-preview"><pre>{text}</pre></div>
    {:else if preview === "image"}<div class="drive-preview"><img src={image} alt={entry.name} /></div>
    {:else if !canPreview}<InlineStatus message={t("previewUnavailable")} />{/if}
    <section class="plugin-stack" aria-label={t("versions")}>
        <SectionHeader title={t("versions")} />
        <PageStatus page={changes} loading={t("loading")} failed={t("failed")} empty={t("empty")}>
            {#snippet retry()}<Button variant="outline" onclick={changes.retry}>{t("retry")}</Button>{/snippet}
        </PageStatus>
        <ListView items={changes.items} keyOf={(item) => item.version} aria-label={t("versions")}>
            {#snippet row(item)}
                <ListItem class="plugin-list-row" selected={version.version === item.version}>
                    <Button disabled={loading || replacing} variant="ghost" aria-pressed={version.version === item.version} onclick={() => select(item)}>
                        {t("version")} {item.version}
                    </Button>
                    <time datetime={new Date(item.created).toISOString()}>{new Intl.DateTimeFormat(locale).format(item.created)}</time>
                    {#if entry.version === item.version}<small>{t("current")}</small>{/if}
                </ListItem>
            {/snippet}
        </ListView>
        {#if changes.next}<Button variant="outline" disabled={changes.loading} onclick={changes.more}>{t("more")}</Button>{/if}
    </section>
</section>

{#snippet back()}<Button variant="ghost" onclick={() => client.open(entry.parent || "root")}>{t("back")}</Button>{/snippet}
{#snippet versionSummary()}<small>{t("version")} {version.version} · {sizeLabel(version.size, locale)}</small>{/snippet}
