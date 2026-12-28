<script lang="ts">
    import type { connect } from "@milo-platform/plugin-ui";
    import { EntityDetails } from "@milo-platform/view/presentation";
    import type { ContactClient } from "../../shared/client";
    import { resourceContact } from "../../shared/client";
    import { translator, type Locale } from "../../shared/i18n";
    import ContactCard from "../../shared/contact-card.svelte";

    let { resource, client, locale, bridge }: {
        resource?: string; client: ContactClient; locale: Locale; bridge: Awaited<ReturnType<typeof connect>>;
    } = $props();
    let t = $derived(translator(locale));

    async function load(resource: string, signal: AbortSignal) {
        const ref = resourceContact(resource);
        if (!ref) return null;
        const contact = await client.get(ref.id, signal);
        if (!contact) return null;
        const [organization, groups] = await Promise.all([
            contact.organization ? client.get(contact.organization, signal) : undefined,
            contact.groups.length ? client.groups(signal) : [],
        ]);
        return { contact, organization: organization?.name, groupNames: groups.filter(group => contact.groups.includes(group.id)).map(group => group.name) };
    }
</script>

<EntityDetails {resource} {load} onRefresh={bridge.onRefresh} onDataChanged={bridge.onVisibleDataChanged}
    loading={t("loading")} empty={t("selectDetails")} failed={t("viewFailed")} retry={t("retry")}>
    {#snippet children({ contact, organization, groupNames })}
        <ContactCard {contact} {organization} {groupNames} {t} {locale} stacked inspector
            edit={() => void client.edit(contact.kind, contact.id).catch(() => bridge.notify({
                severity: "error", title: t("actionFailed"), titleMessage: { key: "actionFailed" },
            }).catch(() => {}))} />
    {/snippet}
</EntityDetails>
