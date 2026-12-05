<script lang="ts">
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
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
    {#snippet loading(locale)}<LoadingState class="plugin-page" message={translator(locale)("loading")} />{/snippet}
    {#snippet failed(locale, retry)}
        <ErrorState class="plugin-page" message={translator(locale)("failed")}>
            {#snippet action()}<Button variant="outline" onclick={retry}>{translator(locale)("retry")}</Button>{/snippet}
        </ErrorState>
    {/snippet}
</ExtensionSurface>
