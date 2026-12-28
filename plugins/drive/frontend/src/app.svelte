<script lang="ts">
    import ModalLayout from "@milo-platform/ui/modal-layout";
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import Inspector from "./inspector.svelte";
    import DesktopBrowser from "./desktop-browser.svelte";
    import { desktopClient } from "../../shared/desktop-client";
    import Sidebar from "./sidebar.svelte";
    import Settings from "./settings.svelte";
    import Transfers from "./transfers.svelte";
    import UploadDialog from "./upload-dialog.svelte";
    import FolderDialog from "./folder-dialog.svelte";
    import { driveClient, owner } from "../../shared/client";
    import { translator } from "../../shared/i18n";
</script>

<Surface feedback={{ loading: translator("en")("loading"), failed: translator("en")("failed"), class: "plugin-page" }}>
    {#snippet children(bridge, locale, context)}
        {@const { surface } = context}
        {@const desktop = desktopClient(bridge)}
        {#if surface.kind === "view" && surface.id === owner + ".inspector"}
            <Inspector {bridge} {locale} resource={context.resources.find(item => item.id === owner + ".browser")?.resource} />
        {:else if surface.kind === "view" && surface.id === owner + ".sidebar"}
            <Sidebar {bridge} client={desktop} {locale} active={context.resources.find(item => item.id === owner + ".browser")?.resource} />
        {:else if surface.kind === "settings" && surface.id === owner + ".settings"}
            <Settings section={surface.section} {bridge} client={desktop} {locale} />
        {:else if surface.kind === "panel" && surface.id === owner + ".transfers"}
            <Transfers {bridge} client={desktop} {locale} />
        {:else if surface.kind === "editor" && surface.id === owner + ".browser"}
            <DesktopBrowser {bridge} client={desktop} {locale} resource={surface.resource ?? "root"} />
        {:else if surface.kind === "dialog" && surface.id === owner + ".upload-picker"}
            <ModalLayout embedded><UploadDialog {bridge} client={desktop} {locale} /></ModalLayout>
        {:else if surface.kind === "dialog" && surface.id === owner + ".new-folder-dialog"}
            <ModalLayout embedded><FolderDialog client={driveClient(bridge)} t={translator(locale)} onStatus={bridge.setDialogStatus}
                cancel={bridge.requestDialogClose} saved={async () => {
                    bridge.dataChanged();
                    await bridge.notify({
                        severity: "success", title: translator(locale)("folderCreated"), titleMessage: { key: "folderCreated" },
                    }).catch(() => {});
                    bridge.completeDialog();
                }} /></ModalLayout>
        {/if}
    {/snippet}
</Surface>
