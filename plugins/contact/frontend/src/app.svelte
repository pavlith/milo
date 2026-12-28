<script lang="ts">
    import ModalLayout from "@milo-platform/ui/modal-layout";
    import type { PluginBridge } from "@milo-platform/plugin-ui";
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


    function initialize(bridge: PluginBridge) {
        if (bridge.surface.id === "pavlith.contact.browser") {
            const section = sections.find((key) => key === bridge.surface.resource);
            if (section) bridge.setResourceTitle({ en: translator("en")(section), ru: translator("ru")(section) }, sectionIcons[section]);
        }
    }
</script>

<Surface onConnected={initialize} feedback={{ loading: translator("en")("loading"), failed: translator("en")("failed"), class: "plugin-page" }}>
    {#snippet children(bridge, locale, context)}
        {@const { surface } = context}
        {@const client = contactClient(bridge, bridge.dataChanged)}
        {#if surface.kind === "settings" && surface.id === "pavlith.contact.settings"}
            <ContactSettings onStatus={bridge.setDialogStatus} {client} {locale} section={surface.section} onChanged={bridge.dataChanged}
                saveVCard={(token, signal) => bridge.saveFile("pavlith.contact.vcard", surface.id, { token }, signal)} />
        {:else if surface.kind === "dialog"}
            <ModalLayout embedded class="contact-dialog milo-form">
                {#if surface.id === "pavlith.contact.view-dialog"}
                    <ContactDetailDialog {client} {locale} resource={surface.resource ?? ""}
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
        {:else if surface.kind === "view" && surface.id === "pavlith.contact.inspector"}
            <Inspector {bridge} {client} {locale} resource={context.resources[0]?.resource} />
        {:else if surface.kind === "view" && surface.id === "pavlith.contact.sidebar"}
            <Sidebar {bridge} onGroupRemoved={(id) => bridge.closeResource("pavlith.contact.browser", "group:" + id, "all")} {client} {locale} onRefresh={bridge.onRefresh} onDataChanged={bridge.onVisibleDataChanged}
                presentation={{ initial: bridge.surfaceState, save: bridge.setSurfaceState }}
                active={context.resources.find((item) => item.id === "pavlith.contact.browser")?.resource} />
        {:else if surface.kind === "editor" && surface.id === "pavlith.contact.browser"}
            <ContactList {client} {locale} resource={surface.resource} columnStorage={bridge.columnStorage}
                onSelectEntity={bridge.setViewSelection}
                presentation={{ initial: bridge.surfaceState, save: bridge.setSurfaceState }}
                onGroupRemoved={(id) => bridge.closeResource("pavlith.contact.browser", "group:" + id, "all")}
                onContactsRemoved={async (ids) => {
                    for (const id of ids) await bridge.closeResource("pavlith.contact.editor", id);
                }}
                onGroupTitle={(name) => bridge.setResourceTitle(contactTitle(name), sectionIcons.groups)}
                onDataChanged={bridge.onDataChanged} active={context.resources.some(({ id, resource }) => id === surface.id && resource === surface.resource)} />
        {:else if surface.kind === "editor" && surface.id === "pavlith.contact.editor" && surface.resource}
            <ContactEditor {client} {locale} resource={surface.resource} onDirty={bridge.setResourceDirty} onTitle={bridge.setResourceTitle}
                edit={(contact) => client.edit(contact.kind, contact.id)} onDataChanged={bridge.onDataChanged} />
        {/if}
    {/snippet}
</Surface>
