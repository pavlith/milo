<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import { ContentHeader } from "@milo-platform/ui/section";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { sizeLabel, type Entry } from "../../shared/client";
    import { cloudRoot, type DesktopClient } from "../../shared/desktop-client";
    import { errorLabel } from "../../shared/desktop-presentation";
    import { isPreviewImage, readPreview, previewImageURL } from "./preview";
    import { translator, type Locale } from "../../shared/i18n";

    let { client, locale, entry }: { client: DesktopClient; locale: Locale; entry: Entry } = $props();
    let t = $derived(translator(locale));
    let canPreview = $derived(entry.size <= 1024 * 1024 &&
        (isPreviewImage(entry.mime) || entry.mime.startsWith("text/") || ["application/json", "application/xml"].includes(entry.mime)));
    let busy = $state(false);
    let failed = $state("");
    let image = $state("");
    let content = $state<string>();
    let scope = new AbortController();

    $effect(() => {
        entry.id;
        image = ""; content = undefined; failed = ""; busy = false;
        scope = new AbortController();
        const current = scope;
        return () => current.abort();
    });
    async function run(operation: (signal: AbortSignal) => Promise<void>) {
        if (busy) return;
        const signal = scope.signal;
        busy = true;
        failed = "";
        try { await operation(signal); }
        catch (error) { if (!signal.aborted) failed = errorLabel(error, t); }
        finally { if (!signal.aborted) busy = false; }
    }
    async function preview() {
        await run(async signal => {
            const { mime, bytes } = await readPreview(client, entry.id, false, signal);
            if (isPreviewImage(mime)) {
                image = previewImageURL(mime, bytes);
                content = undefined;
            } else {
                content = new TextDecoder().decode(bytes);
                image = "";
            }
        });
    }
</script>

<section class="plugin-page plugin-stack" aria-label={entry.name}>
    <ContentHeader label={entry.name} />
    <small>{sizeLabel(entry.size, locale)} · {entry.mime}</small>
    <Toolbar aria-label={t("actions")} {busy}>
        <Button variant="ghost" onclick={() => client.open(entry.parent || cloudRoot)}>{t("back")}</Button>
        <Button variant="outline" disabled={busy} onclick={() => run(() => client.beginTransfer("download", entry.id))}>{t("download")}</Button>
        {#if canPreview}<Button variant="outline" disabled={busy} onclick={preview}>{t("preview")}</Button>{/if}
        {#if entry.mime === "application/pdf"}<Button variant="outline" disabled={busy} onclick={() => run(() => client.openFile(entry.id))}>{t("openPDF")}</Button>{/if}
        {#if entry.publicURL}<Button variant="outline" disabled={busy} onclick={() => run(() => client.openLink(entry.id))}>{t("openLink")}</Button>{/if}
    </Toolbar>
    {#if failed}<ErrorState message={failed} />{/if}
    {#if busy}<LoadingState message={t("prepare")} />{/if}
    {#if image}<div class="drive-preview"><img src={image} alt={entry.name} /></div>
    {:else if content !== undefined}<div class="drive-preview"><pre>{content}</pre></div>
    {:else if !canPreview && entry.mime !== "application/pdf"}<small>{t("previewUnavailable")}</small>{/if}
</section>
