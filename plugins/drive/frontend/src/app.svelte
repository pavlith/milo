<script lang="ts">
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import type { ActiveResource, connect } from "@milo-platform/plugin-ui";
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import Inspector from "./inspector.svelte";
    import Browser from "../../shared/browser.svelte";
    import CloudBrowser from "./cloud-browser.svelte";
    import { desktopClient, isCloud } from "../../shared/desktop-client";
    import Sidebar from "./sidebar.svelte";
    import Settings from "./settings.svelte";
    import Transfers from "./transfers.svelte";
    import UploadDialog from "./upload-dialog.svelte";
    import FolderDialog from "./folder-dialog.svelte";
    import { driveClient, owner } from "../../shared/client";
    import { translator } from "../../shared/i18n";
    let resources = $state.raw<readonly ActiveResource[]>([]);
    function onConnected(bridge: Awaited<ReturnType<typeof connect>>) {
        bridge.onResources(items => { resources = items; });
    }
</script>

<Surface {onConnected}>
    {#snippet children(bridge, locale)}
        {@const desktop = desktopClient(bridge)}
        {#if bridge.surface.id === owner + ".inspector"}
            <Inspector {bridge} {locale} resource={resources.find(item => item.id === owner + ".browser")?.resource} />
        {:else if bridge.surface.id === owner + ".sidebar"}
            <Sidebar {bridge} client={desktop} {locale} active={resources.find(item => item.id === owner + ".browser")?.resource} />
        {:else if bridge.surface.id === owner + ".settings"}
            <Settings {bridge} client={desktop} {locale} />
        {:else if bridge.surface.id === owner + ".transfers"}
            <Transfers client={desktop} {locale} />
        {:else if bridge.surface.kind === "editor" && isCloud(bridge.surface.resource ?? "")}
            <CloudBrowser {bridge} {locale} resource={bridge.surface.resource ?? "yandex"} columnStorage={bridge.columnStorage} />
        {:else if bridge.surface.kind === "editor"}
            {@const client = driveClient(bridge, (id, version, signal) => bridge.saveFile(owner + ".version-file", id, { version }, signal))}
            <Browser {client} {locale} resource={bridge.surface.resource} onTitle={bridge.setResourceTitle} onDataChanged={bridge.onDataChanged} columnStorage={bridge.columnStorage} />
        {:else if bridge.surface.kind === "dialog" && bridge.surface.id === owner + ".upload-picker"}
            <UploadDialog {bridge} client={desktop} {locale} />
        {:else if bridge.surface.kind === "dialog" && bridge.surface.id === owner + ".new-folder-dialog"}
            <FolderDialog client={driveClient(bridge)} t={translator(locale)} onStatus={bridge.setDialogStatus}
                cancel={bridge.requestDialogClose} saved={async () => {
                    bridge.dataChanged();
                    await bridge.notify({ severity: "success", title: translator(locale)("folderCreated") }).catch(() => {});
                    bridge.completeDialog();
                }} />
        {/if}
    {/snippet}
    {#snippet loading()}<LoadingState class="plugin-page" message={translator("en")("loading")} />{/snippet}
    {#snippet failed()}<ErrorState class="plugin-page" message={translator("en")("failed")} />{/snippet}
</Surface>
