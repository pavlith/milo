<script lang="ts">
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import type { ActiveResource, connect } from "@milo-platform/plugin-ui";
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import ContactList from "../../shared/contact-list.svelte";
    import ContactEditor from "../../shared/contact-editor.svelte";
    import { contactClient, contactTitle } from "../../shared/client";
    import { translator } from "../../shared/i18n";
    import Sidebar from "./sidebar.svelte";

    let resources = $state.raw<readonly ActiveResource[]>([]);

    function title(resource?: string) {
        const section = resource === "favorites" || resource === "persons" || resource === "organizations" ||
            resource === "groups" || resource === "all" ? resource : "contacts";
        return { en: translator("en")(section), ru: translator("ru")(section) };
    }
    function initialize(bridge: Awaited<ReturnType<typeof connect>>) {
        bridge.onResources((value) => { resources = value; });
        if (bridge.surface.id === "pavlith.contact.browser") bridge.setResourceTitle(title(bridge.surface.resource));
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
        {@const client = contactClient(bridge)}
        {#if bridge.surface.kind === "view"}
            <Sidebar {client} {locale} onRefresh={bridge.onRefresh} active={resources.find((item) => item.id === "pavlith.contact.browser")?.resource} />
        {:else if bridge.surface.id === "pavlith.contact.browser"}
            <ContactList {client} {locale} resource={bridge.surface.resource}
                onGroupTitle={(name) => bridge.setResourceTitle(contactTitle(name))}
                onReturn={(refresh) => onReturn(bridge, refresh)} />
        {:else if bridge.surface.resource}
            <ContactEditor {client} {locale} resource={bridge.surface.resource} onDirty={bridge.setResourceDirty} onTitle={bridge.setResourceTitle} />
        {/if}
    {/snippet}
    {#snippet failed()}<ErrorState class="plugin-page" message={translator("en")("failed")} />{/snippet}
    {#snippet loading()}<LoadingState class="plugin-page" message={translator("en")("loading")} />{/snippet}
</Surface>
