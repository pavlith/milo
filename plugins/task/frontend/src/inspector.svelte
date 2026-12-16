<script lang="ts">
    import type { connect } from "@milo-platform/plugin-ui";
    import { ContentHeader } from "@milo-platform/ui/section";
    import { AttributePresenter, DateValue, EntityBadge, EntityDetails, EntityLink, PropertyList, PropertySection } from "@milo-platform/view/presentation";
    import { taskClient, taskResource } from "../../shared/client";
    import { translator, type Locale } from "../../shared/i18n";

    let { resource, locale, bridge }: {
        resource?: string; locale: Locale; bridge: Awaited<ReturnType<typeof connect>>;
    } = $props();
    const client = $derived(taskClient(bridge));
    const t = $derived(translator(locale));
    const formatter = $derived(new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeZone: "UTC" }));

    async function load(resource: string, signal: AbortSignal) {
        const id = taskResource(resource)?.id;
        if (!id) return null;
        const task = await client.get(id, signal);
        if (!task) return null;
        const parent = task.parent ? await client.get(task.parent, signal) : null;
        return { task, parent };
    }
</script>

<EntityDetails {resource} {load} onRefresh={bridge.onRefresh} onDataChanged={bridge.onDataChanged}
    loading={t("loading")} empty={t("selectDetails")} failed={t("failed")} retry={t("retry")}>
    {#snippet children({ task, parent })}
        <ContentHeader label={task.title} title={task.title}>
            {#snippet summary()}<EntityBadge label={t(task.status)} />{/snippet}
        </ContentHeader>
        <PropertySection title={t("details")}>
        <PropertyList stacked>
            <AttributePresenter label={t("priority")} text={t(task.priority)} />
            {#if task.project}<AttributePresenter label={t("project")} text={task.project} />{/if}
            {#if task.due}
                <AttributePresenter label={t("due")}>
                    {#snippet value()}<DateValue value={task.due} {formatter} />{/snippet}
                </AttributePresenter>
            {/if}
            {#if parent}
                <AttributePresenter label={t("parent")}>
                    {#snippet value()}
                        <EntityLink onclick={() => void client.open(parent.id).catch(() =>
                            bridge.notify({ severity: "error", title: t("actionFailed") }).catch(() => {}))}>{parent.title}</EntityLink>
                    {/snippet}
                </AttributePresenter>
            {/if}
            {#if task.notes}<AttributePresenter label={t("notes")} text={task.notes} />{/if}
        </PropertyList>
        </PropertySection>
    {/snippet}
</EntityDetails>
