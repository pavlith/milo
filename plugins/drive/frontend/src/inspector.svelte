<script lang="ts">
    import type { connect } from "@milo-platform/plugin-ui";
    import { ContentHeader } from "@milo-platform/ui/section";
    import { AttributePresenter, DateValue, EntityBadge, EntityDetails, EntityLink, PropertyList } from "@milo-platform/view/presentation";
    import { validResourceID } from "@milo-platform/plugin-ui/workspace";
    import FileIcon from "@lucide/svelte/icons/file";
    import FolderIcon from "@lucide/svelte/icons/folder";
    import { driveClient, sizeLabel } from "../../shared/client";
    import { translator, type Locale } from "../../shared/i18n";

    let { resource, locale, bridge }: {
        resource?: string; locale: Locale; bridge: Awaited<ReturnType<typeof connect>>;
    } = $props();
    const client = $derived(driveClient(bridge));
    const t = $derived(translator(locale));
    const formatter = $derived(new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" }));

    async function load(id: string, signal: AbortSignal) {
        if (!validResourceID(id)) return null;
        const entry = await client.entry(id, signal);
        const parent = entry.parent ? await client.entry(entry.parent, signal) : undefined;
        return { entry, parentName: parent?.name ?? t("home") };
    }
</script>

<EntityDetails resource={resource && validResourceID(resource) ? resource : undefined} {load}
    onRefresh={bridge.onRefresh} onDataChanged={bridge.onDataChanged}
    loading={t("loading")} empty={t("selectDetails")} failed={t("failed")} retry={t("retry")}>
    {#snippet children({ entry, parentName })}
        {@const Icon = entry.kind === "folder" ? FolderIcon : FileIcon}
        <ContentHeader label={entry.name} title={entry.name}>
            {#snippet icon()}<Icon aria-hidden="true" />{/snippet}
            {#snippet summary()}<EntityBadge label={t(entry.kind)} />{/snippet}
        </ContentHeader>
        <PropertyList stacked>
            <AttributePresenter label={t("updated")}>
                {#snippet value()}<DateValue value={entry.updated} {formatter} />{/snippet}
            </AttributePresenter>
            {#if entry.kind === "file"}
                <AttributePresenter label={t("size")} text={sizeLabel(entry.size, locale)} />
                <AttributePresenter label={t("version")} text={entry.version} />
            {/if}
            <AttributePresenter label={t("folder")}>
                {#snippet value()}
                    <EntityLink onclick={() => void client.open(entry.parent || "root").catch(() =>
                        bridge.notify({ severity: "error", title: t("actionFailed") }).catch(() => {}))}>{parentName}</EntityLink>
                {/snippet}
            </AttributePresenter>
        </PropertyList>
    {/snippet}
</EntityDetails>
