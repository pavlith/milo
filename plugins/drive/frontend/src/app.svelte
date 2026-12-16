<script lang="ts">
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import Browser from "../../shared/browser.svelte";
    import FolderDialog from "./folder-dialog.svelte";
    import { driveClient, owner } from "../../shared/client";
    import { translator } from "../../shared/i18n";
</script>

<Surface>
    {#snippet children(bridge, locale)}
        {#if bridge.surface.kind === "editor"}
            {@const client = driveClient(bridge, (id, version, signal) => bridge.saveFile(owner + ".version-file", id, { version }, signal))}
            <Browser {client} {locale} resource={bridge.surface.resource} onTitle={bridge.setResourceTitle} onDataChanged={bridge.onDataChanged} />
        {:else if bridge.surface.kind === "dialog" && bridge.surface.id === owner + ".new-folder-dialog"}
            <FolderDialog client={driveClient(bridge)} t={translator(locale)} onStatus={bridge.setDialogStatus}
                cancel={bridge.requestDialogClose} saved={() => { bridge.dataChanged(); bridge.completeDialog(); }} />
        {/if}
    {/snippet}
    {#snippet loading()}<LoadingState class="plugin-page" message={translator("en")("loading")} />{/snippet}
    {#snippet failed()}<ErrorState class="plugin-page" message={translator("en")("failed")} />{/snippet}
</Surface>
