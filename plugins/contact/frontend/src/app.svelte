<script lang="ts">
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import type { ActiveResource, connect } from "@milo-platform/plugin-ui";
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import ContactList from "../../shared/contact-list.svelte";
    import ContactEditor from "../../shared/contact-editor.svelte";
    import { contactClient, contactTitle } from "../../shared/client";
    import { translator } from "../../shared/i18n";
    import EditorDialog from "./editor-dialog.svelte";
    import Sidebar from "./sidebar.svelte";

    let resources = $state.raw<readonly ActiveResource[]>([]);

    function title(resource?: string) {
        const section = resource === "favorites" || resource === "persons" || resource === "organizations" ||
            resource === "groups" || resource === "all" ? resource : resource?.startsWith("group:") ? "groups" : "contacts";
        return { en: translator("en")(section), ru: translator("ru")(section) };
    }
    function initialize(bridge: Awaited<ReturnType<typeof connect>>) {
        bridge.onResources((value) => { resources = value; });
        if (bridge.surface.id === "pavlith.contact.browser") {
            const resource = bridge.surface.resource;
            const group = resource === "groups" || resource?.startsWith("group:");
            if (!resource?.startsWith("group:")) bridge.setResourceTitle(title(resource), group ? "folder" : undefined);
        }
    }
    function onReturn(bridge: Awaited<ReturnType<typeof connect>>, refresh: () => void) {
        let visible: boolean | undefined;
        return bridge.onResources((items) => {
            const next = items.some((item) => item.id === bridge.surface.id && item.resource === bridge.surface.resource);
            const returning = visible === false && next;
            visible = next;
            if (returning) refresh();
        });
    }
</script>

<Surface onConnected={initialize}>
    {#snippet children(bridge, locale)}
        {@const client = contactClient(bridge, bridge.dataChanged)}
        {#if bridge.surface.kind === "dialog"}
            <div class="h-dvh bg-popover text-popover-foreground">
                <EditorDialog {client} {locale} surface={bridge.surface} onStatus={bridge.setDialogStatus}
                    saved={(id, name, group) => {
                        bridge.updateResourceTitles(group ? "pavlith.contact.browser" : "pavlith.contact.editor",
                            group ? "group:" + id : id, contactTitle(name), group ? "folder" : undefined);
                        bridge.completeDialog();
                    }} cancel={bridge.requestDialogClose} />
            </div>
        {:else if bridge.surface.kind === "view"}
            <Sidebar onGroupRemoved={(id) => bridge.closeResource("pavlith.contact.browser", "group:" + id, "all")} {client} {locale} onRefresh={bridge.onRefresh} onDataChanged={bridge.onDataChanged}
                presentation={{ initial: bridge.surfaceState, save: bridge.setSurfaceState }}
                active={resources.find((item) => item.id === "pavlith.contact.browser")?.resource} />
        {:else if bridge.surface.id === "pavlith.contact.browser"}
            <ContactList {client} {locale} resource={bridge.surface.resource}
                presentation={{ initial: bridge.surfaceState, save: bridge.setSurfaceState }}
                onGroupRemoved={(id) => bridge.closeResource("pavlith.contact.browser", "group:" + id, "all")}
                onContactsRemoved={async (ids) => {
                    for (const id of ids) await bridge.closeResource("pavlith.contact.editor", id);
                }}
                onGroupTitle={(name) => bridge.setResourceTitle(contactTitle(name), "folder")}
                onDataChanged={bridge.onDataChanged} onReturn={(refresh) => onReturn(bridge, refresh)} />
        {:else if bridge.surface.resource}
            <ContactEditor {client} {locale} resource={bridge.surface.resource} onDirty={bridge.setResourceDirty} onTitle={bridge.setResourceTitle}
                edit={(contact) => client.edit(contact.kind, contact.id)} onDataChanged={bridge.onDataChanged} />
        {/if}
    {/snippet}
    {#snippet failed()}<ErrorState class="plugin-page" message={translator("en")("failed")} />{/snippet}
    {#snippet loading()}<LoadingState class="plugin-page" message={translator("en")("loading")} />{/snippet}
</Surface>
