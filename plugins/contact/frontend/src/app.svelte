<script lang="ts">
    import { onMount } from "svelte";
    import { connect, type ActiveResource } from "@milo-platform/extension-ui";
    import ContactList from "../../shared/contact-list.svelte";
    import ContactEditor from "../../shared/contact-editor.svelte";
    import { contactClient } from "../../shared/client";
    import { translator, type Locale } from "../../shared/i18n";
    import Sidebar from "./sidebar.svelte";
    let bridge = $state.raw<Awaited<ReturnType<typeof connect>>>();
    let locale = $state<Locale>("en");
    let resources = $state.raw<readonly ActiveResource[]>([]);
    let failed = $state(false);
    let client = $derived(bridge ? contactClient(bridge) : undefined);
    let t = $derived(translator(locale));

    function title(resource?: string) {
        const section = resource === "favorites" || resource === "persons" || resource === "organizations" ||
            resource === "groups" || resource === "all" ? resource : "contacts";
        return { en: translator("en")(section), ru: translator("ru")(section) };
    }
    onMount(() => {
        let alive = true;
        let close: (() => void) | undefined;
        void connect().then((connected) => {
            if (!alive) { connected.close(); return; }
            close = connected.close;
            connected.onLocale((value) => { locale = value; document.documentElement.lang = value; });
            connected.onAppearance(({ theme, colors }) => {
                const root = document.documentElement;
                root.classList.toggle("dark", theme === "dark");
                for (const [token, value] of Object.entries(colors)) root.style.setProperty("--" + token, value);
            });
            connected.onResources((value) => { resources = value; });
            if (connected.surface.id === "pavlith.contact.browser") connected.setResourceTitle(title(connected.surface.resource));
            bridge = connected;
        }).catch(() => { if (alive) failed = true; });
        return () => { alive = false; close?.(); };
    });
</script>

{#if client && bridge}
    {#if bridge.surface.kind === "view"}
        <Sidebar {client} {locale} onRefresh={bridge.onRefresh} active={resources.find((item) => item.id === "pavlith.contact.browser")?.resource} />
    {:else if bridge.surface.id === "pavlith.contact.browser"}
        <ContactList {client} {locale} resource={bridge.surface.resource} />
    {:else if bridge.surface.resource}
        <ContactEditor {client} {locale} resource={bridge.surface.resource} onDirty={bridge.setResourceDirty} onTitle={bridge.setResourceTitle} />
    {/if}
{:else if failed}
    <p role="alert">{t("failed")}</p>
{:else}
    <p role="status">{t("loading")}</p>
{/if}
