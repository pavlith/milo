<script lang="ts">
    import type { ActiveResource, connect } from "@milo-platform/plugin-ui";
    import MailIcon from "@lucide/svelte/icons/mail";
    import FolderIcon from "@lucide/svelte/icons/folder";
    import { ContentHeader } from "@milo-platform/ui/section";
    import { AttributePresenter, DateValue, EntityBadge, EntityDetails, PropertyList, PropertySection } from "@milo-platform/view/presentation";
    import { inboxId, messageId, type Locale, type MailClient } from "../../shared/client";
    import { folderLabel, translator } from "../../shared/i18n";

    let { active, client, locale, bridge }: {
        active?: ActiveResource; client: MailClient; locale: Locale; bridge: Awaited<ReturnType<typeof connect>>;
    } = $props();
    const t = $derived(translator(locale));
    const formatter = $derived(new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" }));

    async function load(resource: string, signal: AbortSignal) {
        if (active?.id === messageId) return { message: await client.message(resource, signal) };
        if (active?.id === inboxId) {
            const folder = await client.folder(resource, signal);
            return folder ? { folder } : null;
        }
        return null;
    }
</script>

{#key active?.id}
    <EntityDetails resource={active?.resource} {load} onRefresh={bridge.onRefresh} onDataChanged={bridge.onVisibleDataChanged}
        loading={t("loading")} empty={t("selectDetails")} failed={t("openFailed")} retry={t("retry")}>
        {#snippet children({ folder, message })}
            {#if message}
                <ContentHeader variant="inspector" label={t("metadata.message")} title={message.Subject || t("noSubject")}>
                    {#snippet icon()}<MailIcon aria-hidden="true" />{/snippet}
                    {#snippet summary()}<EntityBadge label={t(message.Unread ? "unread" : "read")} />{/snippet}
                </ContentHeader>
                <PropertySection title={t("details")}>
                <PropertyList stacked>
                    <AttributePresenter label={t("sender")} text={message.From || t("unknownSender")} />
                    {#if message.ReceivedAt}
                        <AttributePresenter label={t("received")}>
                            {#snippet value()}<DateValue value={message.ReceivedAt * 1000} {formatter} />{/snippet}
                        </AttributePresenter>
                    {/if}
                </PropertyList>
                </PropertySection>
            {:else if folder}
                <ContentHeader variant="inspector" label={t("folder")} title={folderLabel(t, folder)}>
                    {#snippet icon()}<FolderIcon aria-hidden="true" />{/snippet}
                    {#snippet summary()}<EntityBadge label={t("folder")} />{/snippet}
                </ContentHeader>
                <PropertySection title={t("details")}>
                <PropertyList stacked>
                    <AttributePresenter label={t("cachedUnread")} text={folder.unread ?? 0} />
                    {#if folder.address}<AttributePresenter label={t("account")} text={folder.address} />{/if}
                </PropertyList>
                </PropertySection>
            {/if}
        {/snippet}
    </EntityDetails>
{/key}
