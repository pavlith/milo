<script lang="ts">
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import type { connect, ActiveResource } from "@milo-platform/plugin-ui";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import ModalLayout from "@milo-platform/ui/modal-layout";
    import Sidebar from "./sidebar.svelte";
    import Editor from "./editor.svelte";
 import TemplatePage from "./template-page.svelte";
    import CollectionEditor from "./collection-editor.svelte";
    import FolderDialog from "./folder-dialog.svelte";
    import { collectionClient } from "./collections";
    import { documentClient, owner } from "./client";
    import { translator } from "./i18n";

    let resources = $state.raw<readonly ActiveResource[]>([]);
    function onConnected(bridge: Awaited<ReturnType<typeof connect>>) {
        if (bridge.surface.kind === "view") bridge.onResources(items => { resources = items; });
    }
</script>

<Surface {onConnected}>
    {#snippet children(bridge, locale)}
        {@const client = documentClient(bridge, bridge.surface.kind === "dialog")}
        {@const collections = collectionClient(bridge)}
        {#if bridge.surface.kind === "view"}
            <Sidebar {client} {locale} active={resources.find(item => item.id === owner + ".editor")?.resource}
                onDataChanged={bridge.onDataChanged} onRefresh={bridge.onRefresh} onChanged={bridge.dataChanged}
                presentation={{ initial: bridge.surfaceState, save: bridge.setSurfaceState }} />
        {:else if bridge.surface.kind === "dialog" && bridge.surface.id === owner + ".new-folder-dialog"}
            <ModalLayout embedded>
                <FolderDialog {client} t={translator(locale)} onStatus={bridge.setDialogStatus}
                    cancel={bridge.requestDialogClose} saved={() => {
                        bridge.dataChanged();
                        bridge.completeDialog();
                    }} />
            </ModalLayout>
        {:else if bridge.surface.kind === "dialog" && bridge.surface.id === owner + ".record-page-dialog" && bridge.surface.resource}
            {@const resource = bridge.surface.resource}
            {#key resource}
                <Editor {client} {collections} {locale} {resource} peek
                    onResourceAnchor={bridge.onResourceAnchor}
                    onDirty={(dirty, saving = false) => bridge.setDialogStatus(dirty, saving)}
                    onTitle={(value) => bridge.updateResourceTitles(owner + ".editor", resource, value)}
                    onChanged={bridge.dataChanged} onDataChanged={bridge.onDataChanged}
                    onCanonicalize={async () => false} onClose={async () => { bridge.requestDialogClose(); return true; }} />
            {/key}
        {:else if bridge.surface.id === owner + ".collection-editor" && bridge.surface.resource}
            {#key bridge.surface.resource}
                <CollectionEditor client={collections} documents={client} {locale} resource={bridge.surface.resource} onResourceAnchor={bridge.onResourceAnchor}
                    onDirty={bridge.setResourceDirty} onTitle={bridge.setResourceTitle} onChanged={bridge.dataChanged} onDataChanged={bridge.onDataChanged}
                    onCanonicalize={bridge.canonicalizeResource} onClose={(current) => bridge.closeResource(owner + ".collection-editor", current)} />
            {/key}
        {:else if bridge.surface.id === owner + ".template-editor" && bridge.surface.resource}
 {#key bridge.surface.resource}<TemplatePage {bridge} {locale} resource={bridge.surface.resource}/>{/key}
 {:else if bridge.surface.resource}
            {@const resource = bridge.surface.resource}
            {#key resource}
                <Editor {client} {collections} {locale} {resource} initialViewAnchor={bridge.surfaceState} rememberViewAnchor={bridge.setSurfaceState}
                    onResourceAnchor={bridge.onResourceAnchor} onDirty={bridge.setResourceDirty} onTitle={bridge.setResourceTitle}
                    onChanged={bridge.dataChanged} onDataChanged={bridge.onDataChanged} onCanonicalize={bridge.canonicalizeResource}
                    onClose={(current) => bridge.closeResource(owner + ".editor", current)} />
            {/key}
        {/if}
    {/snippet}
    {#snippet loading()}<LoadingState message={translator("en")("loading")} />{/snippet}
    {#snippet failed()}<ErrorState message={translator("en")("failed")} />{/snippet}
</Surface>
