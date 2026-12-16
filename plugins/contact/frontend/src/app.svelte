<script lang="ts">
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import ModalLayout from "@milo-platform/ui/modal-layout";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import type { ActiveResource, connect } from "@milo-platform/plugin-ui";
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import ContactList from "../../shared/contact-list.svelte";
    import ContactEditor from "../../shared/contact-editor.svelte";
    import { contactClient, contactTitle, sections } from "../../shared/client";
    import { sectionIcons } from "../../shared/section-icons";
    import { translator } from "../../shared/i18n";
    import EditorDialog from "./editor-dialog.svelte";
    import ContactDetailDialog from "./contact-detail-dialog.svelte";
    import Inspector from "./inspector.svelte";
    import Sidebar from "./sidebar.svelte";
    import ContactSettings from "../../shared/contact-settings.svelte";

    let resources = $state.raw<readonly ActiveResource[]>([]);

    function initialize(bridge: Awaited<ReturnType<typeof connect>>) {
        bridge.onResources((value) => { resources = value; });
        if (bridge.surface.id === "pavlith.contact.browser") {
            const section = sections.find((key) => key === bridge.surface.resource);
            if (section) bridge.setResourceTitle({ en: translator("en")(section), ru: translator("ru")(section) }, sectionIcons[section]);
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
        {#if bridge.surface.kind === "settings"}
            <ContactSettings {client} {locale} section={bridge.surface.section} onChanged={bridge.dataChanged}
                saveVCard={(token, signal) => bridge.saveFile("pavlith.contact.vcard", bridge.surface.id, { token }, signal)} />
        {:else if bridge.surface.kind === "dialog"}
            <ModalLayout embedded class="contact-dialog milo-form">
                {#if bridge.surface.id === "pavlith.contact.view-dialog"}
                    <ContactDetailDialog {client} {locale} resource={bridge.surface.resource ?? ""}
                        onStatus={bridge.setDialogStatus} cancel={bridge.requestDialogClose}
                        onDataChanged={bridge.onDataChanged} notify={bridge.notify}
                        saved={(id, name) => bridge.updateResourceTitles("pavlith.contact.editor", id, contactTitle(name))} />
                {:else}
                    <EditorDialog {client} {locale} surface={bridge.surface} onStatus={bridge.setDialogStatus}
                        saved={(id, name, group) => {
                            bridge.updateResourceTitles(group ? "pavlith.contact.browser" : "pavlith.contact.editor",
                                group ? "group:" + id : id, contactTitle(name), group ? sectionIcons.groups : undefined);
                            bridge.completeDialog();
                        }} cancel={bridge.requestDialogClose} />
                {/if}
            </ModalLayout>
        {:else if bridge.surface.kind === "view" && bridge.surface.id === "pavlith.contact.inspector"}
            <Inspector {bridge} {client} {locale} resource={resources[0]?.resource} />
        {:else if bridge.surface.kind === "view"}
            <Sidebar onGroupRemoved={(id) => bridge.closeResource("pavlith.contact.browser", "group:" + id, "all")} {client} {locale} onRefresh={bridge.onRefresh} onDataChanged={bridge.onDataChanged}
                presentation={{ initial: bridge.surfaceState, save: bridge.setSurfaceState }}
                active={resources.find((item) => item.id === "pavlith.contact.browser")?.resource} />
        {:else if bridge.surface.id === "pavlith.contact.browser"}
            <ContactList {client} {locale} resource={bridge.surface.resource} columnStorage={bridge.columnStorage}
                onSelectEntity={bridge.setViewSelection}
                presentation={{ initial: bridge.surfaceState, save: bridge.setSurfaceState }}
                onGroupRemoved={(id) => bridge.closeResource("pavlith.contact.browser", "group:" + id, "all")}
                onContactsRemoved={async (ids) => {
                    for (const id of ids) await bridge.closeResource("pavlith.contact.editor", id);
                }}
                onGroupTitle={(name) => bridge.setResourceTitle(contactTitle(name), sectionIcons.groups)}
                onDataChanged={bridge.onDataChanged} onReturn={(refresh) => onReturn(bridge, refresh)} />
        {:else if bridge.surface.resource}
            <ContactEditor {client} {locale} resource={bridge.surface.resource} onDirty={bridge.setResourceDirty} onTitle={bridge.setResourceTitle}
                edit={(contact) => client.edit(contact.kind, contact.id)} onDataChanged={bridge.onDataChanged} />
        {/if}
    {/snippet}
    {#snippet failed()}<ErrorState class="plugin-page" message={translator("en")("failed")} />{/snippet}
    {#snippet loading()}<LoadingState class="plugin-page" message={translator("en")("loading")} />{/snippet}
</Surface>
