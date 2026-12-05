<script lang="ts">
    import type { EditorRendererProps } from "@milo-platform/workbench/editors/registry";
    import ExtensionSurface from "$lib/workbench/mobile/extension-surface.svelte";
    import { getMobileContext } from "$lib/workbench/mobile/context";
    import { documentExporter, documentShare } from "$lib/platform/mobile/documents";
    import { Button } from "@milo-platform/ui/button";
    import Browser from "../shared/browser.svelte";
    import { driveClient, owner } from "../shared/client";
    import { translator } from "../shared/i18n";
    import "../shared/drive.css";

    let { tab }: { tab?: EditorRendererProps["tab"] } = $props();
    const { runtime } = getMobileContext();
    const save = documentExporter(window as Parameters<typeof documentExporter>[0], runtime.lifetime.signal);
    const share = documentShare(navigator, runtime.lifetime.signal);
</script>

<ExtensionSurface {owner}>
    {#snippet children(transport, locale)}
        {@const client = driveClient(transport)}
        <Browser {client} {locale} resource={tab?.resource ?? "root"} mobile
            saveCopy={save ?? undefined} shareCopy={share ? (copy, signal) => share({ file: copy }, signal) : undefined}
            onTitle={(value) => { if (tab) runtime.manager.setResourceTitle(tab, value); }} />
    {/snippet}
    {#snippet loading(locale)}<p class="plugin-page" role="status">{translator(locale)("loading")}</p>{/snippet}
    {#snippet failed(locale, retry)}
        <p class="plugin-page" role="alert">{translator(locale)("failed")} <Button variant="outline" onclick={retry}>{translator(locale)("retry")}</Button></p>
    {/snippet}
</ExtensionSurface>
