<script lang="ts">
    import type { connect } from "@milo-platform/plugin-ui";
    import { ContentHeader } from "@milo-platform/ui/section";
    import { AttributePresenter, DateValue, EntityBadge, EntityDetails, EntityLink, PropertyList, PropertySection } from "@milo-platform/view/presentation";
    import { validResourceID } from "@milo-platform/plugin-ui/workspace";
    import { fileIcon } from "../../shared/file-icon";
    import { sizeLabel } from "../../shared/client";
    import { desktopClient, isCloudEntry, rootFor } from "../../shared/desktop-client";
    import { resourceKey } from "../../shared/desktop-presentation";
    import { translator, type Locale } from "../../shared/i18n";

    let { resource, locale, bridge }: {
        resource?: string; locale: Locale; bridge: Awaited<ReturnType<typeof connect>>;
    } = $props();
    const client = $derived(desktopClient(bridge));
    const validEntry = (id: string) => validResourceID(id) || /^yd:[0-9a-f]{32}$/.test(id);
    const t = $derived(translator(locale));
    const formatter = $derived(new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" }));

    async function load(id: string, signal: AbortSignal) {
        if (!validEntry(id)) return null;
        const entry = await client.entry(id, signal);
        const parentID = entry.parent || rootFor(id);
        const key = resourceKey(parentID);
        const parentName = key ? t(key) : (await client.entry(parentID, signal)).name;
        return { entry, parentName, parentID };
    }
</script>

<EntityDetails resource={resource && validEntry(resource) ? resource : undefined} {load}
    onRefresh={bridge.onRefresh} onDataChanged={bridge.onVisibleDataChanged}
    loading={t("loading")} empty={t("selectDetails")} failed={t("failed")} retry={t("retry")}>
    {#snippet children({ entry, parentName, parentID })}
        {@const Icon = fileIcon(entry)}
        {@const created = entry.created}
        <ContentHeader variant="inspector" label={t(entry.kind)} title={entry.name}>
            {#snippet icon()}<Icon aria-hidden="true" />{/snippet}
            {#snippet summary()}<EntityBadge label={t(entry.kind)} />{/snippet}
        </ContentHeader>
        <PropertySection title={t("details")}>
        <PropertyList stacked>
            {#if created}<AttributePresenter label={t("created")}>
                {#snippet value()}<DateValue value={created} {formatter} />{/snippet}
            </AttributePresenter>{/if}
            <AttributePresenter label={t("updated")}>
                {#snippet value()}<DateValue value={entry.updated} {formatter} />{/snippet}
            </AttributePresenter>
            {#if entry.kind === "file"}
                {#if entry.mime}<AttributePresenter label={t("type")} text={entry.mime} />{/if}
                <AttributePresenter label={t("size")} text={sizeLabel(entry.size, locale)} />
                {#if !isCloudEntry(entry.id)}<AttributePresenter label={t("version")} text={entry.version} />{/if}
            {/if}
            <AttributePresenter label={t("folder")}>
                {#snippet value()}
                    <EntityLink onclick={() => void client.open(parentID).catch(() =>
                        bridge.notify({ severity: "error", title: t("actionFailed"), titleMessage: { key: "actionFailed" } }).catch(() => {}))}>{parentName}</EntityLink>
                {/snippet}
            </AttributePresenter>
        </PropertyList>
        </PropertySection>
    {/snippet}
</EntityDetails>
