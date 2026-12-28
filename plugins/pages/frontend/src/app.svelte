<script lang="ts">
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import ModalLayout from "@milo-platform/ui/modal-layout";
    import Sidebar from "./sidebar.svelte";
    import Editor from "./editor.svelte";
    import TemplatePage from "./template-page.svelte";
    import CollectionEditor from "./collection-editor.svelte";
    import FolderDialog from "./folder-dialog.svelte";
    import { collectionClient } from "./collections";
    import { documentClient, owner } from "./client";
    import { translator } from "./i18n";

</script>

<Surface feedback={{ loading: translator("en")("loading"), failed: translator("en")("failed") }}>
    {#snippet children(bridge, locale, context)}
        {@const { surface } = context}
        {@const client = documentClient(bridge, surface.kind === "dialog")}
        {@const collections = collectionClient(bridge)}
        {#if surface.kind === "view" && surface.id === owner + ".sidebar"}
            <Sidebar {client} {locale} active={context.resources.find(item => item.id === owner + ".editor")?.resource}
                onDataChanged={bridge.onVisibleDataChanged} onRefresh={bridge.onRefresh} onChanged={bridge.dataChanged}
                presentation={{ initial: bridge.surfaceState, save: bridge.setSurfaceState }} />
        {:else if surface.kind === "dialog" && surface.id === owner + ".new-folder-dialog"}
            <ModalLayout embedded>
                <FolderDialog {client} t={translator(locale)} onStatus={bridge.setDialogStatus}
                    cancel={bridge.requestDialogClose} saved={() => {
                        bridge.dataChanged();
                        bridge.completeDialog();
                    }} />
            </ModalLayout>
        {:else if surface.kind === "dialog" && surface.id === owner + ".record-page-dialog" && surface.resource}
            {@const resource = surface.resource}
            {#key resource}
                <Editor {client} {collections} {locale} {resource} peek
                    onResourceAnchor={bridge.onResourceAnchor}
                    onDirty={(dirty, saving = false) => bridge.setDialogStatus(dirty, saving)}
                    onTitle={(value) => bridge.updateResourceTitles(owner + ".editor", resource, value)}
                    onChanged={bridge.dataChanged} onDataChanged={bridge.onDataChanged}
                    onCanonicalize={async () => false} onClose={async () => { bridge.requestDialogClose(); return true; }} />
            {/key}
        {:else if surface.kind === "editor" && surface.id === owner + ".collection-editor" && surface.resource}
            {#key surface.resource}
                <CollectionEditor client={collections} documents={client} {locale} resource={surface.resource} onResourceAnchor={bridge.onResourceAnchor}
                    onDirty={bridge.setResourceDirty} onTitle={bridge.setResourceTitle} onChanged={bridge.dataChanged} onDataChanged={bridge.onDataChanged}
                    onCanonicalize={bridge.canonicalizeResource} onClose={(current) => bridge.closeResource(owner + ".collection-editor", current)} />
            {/key}
        {:else if surface.kind === "editor" && surface.id === owner + ".template-editor" && surface.resource}
            {#key surface.resource}<TemplatePage {bridge} {locale} resource={surface.resource}/>{/key}
        {:else if surface.kind === "editor" && surface.id === owner + ".editor" && surface.resource}
            {@const resource = surface.resource}
            {#key resource}
                <Editor {client} {collections} {locale} {resource} initialViewAnchor={bridge.surfaceState} rememberViewAnchor={bridge.setSurfaceState}
                    onResourceAnchor={bridge.onResourceAnchor} onDirty={bridge.setResourceDirty} onTitle={bridge.setResourceTitle}
                    onChanged={bridge.dataChanged} onDataChanged={bridge.onDataChanged} onCanonicalize={bridge.canonicalizeResource}
                    onClose={(current) => bridge.closeResource(owner + ".editor", current)} />
            {/key}
        {/if}
    {/snippet}
</Surface>
