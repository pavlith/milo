<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import { ContentHeader } from "@milo-platform/ui/section";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { sizeLabel, type Entry } from "../../shared/client";
    import { cloudRoot, type DesktopClient } from "../../shared/desktop-client";
    import { errorLabel } from "../../shared/desktop-presentation";
    import { translator, type Locale } from "../../shared/i18n";

    let { client, locale, entry }: { client: DesktopClient; locale: Locale; entry: Entry } = $props();
    let t = $derived(translator(locale));
    const images = ["image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp"];
    let canPreview = $derived(entry.size <= 1024 * 1024 &&
        (images.includes(entry.mime) || entry.mime.startsWith("text/") || ["application/json", "application/xml"].includes(entry.mime)));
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
            const id = entry.id;
            const first = await client.preview(id, false, "", 0, signal);
            if (!Number.isSafeInteger(first.size) || first.size < 0 || first.size > 1024 * 1024) throw new Error("Invalid preview size");
            const bytes = new Uint8Array(first.size);
            let block = first;
            let offset = 0;
            while (true) {
                signal.throwIfAborted();
                const data = atob(block.data);
                if (block.size !== first.size || block.mime !== first.mime || block.ticket !== first.ticket ||
                    block.next !== offset + data.length || block.next > bytes.length ||
                    (data.length === 0 && offset !== bytes.length)) throw new Error("Invalid preview block");
                for (let i = 0; i < data.length; i++) bytes[offset + i] = data.charCodeAt(i);
                offset = block.next;
                if (offset === bytes.length) break;
                if (!first.ticket) throw new Error("Missing preview ticket");
                block = await client.preview(id, false, first.ticket, offset, signal);
            }
            signal.throwIfAborted();
            if (images.includes(first.mime)) {
                let binary = "";
                for (let start = 0; start < bytes.length; start += 4096) binary += String.fromCharCode(...bytes.subarray(start, start + 4096));
                image = "data:" + first.mime + ";base64," + btoa(binary);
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
