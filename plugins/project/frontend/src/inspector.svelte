<script lang="ts">
    import TaskRelations from "../../shared/task-relations.svelte";
    import LabelChips from "../../shared/label-chips.svelte";
    import type { connect } from "@milo-platform/plugin-ui";
    import ListTodo from "@lucide/svelte/icons/list-todo";
    import ArrowUpRight from "@lucide/svelte/icons/arrow-up-right";
    import { Button } from "@milo-platform/ui/button";
    import { ContentHeader } from "@milo-platform/ui/section";
    import { AttributePresenter, DateValue, EntityBadge, EntityDetails, EntityLink, PropertyList, PropertySection } from "@milo-platform/view/presentation";
    import { taskClient, taskResource, statusLabel } from "../../shared/client";
    import { translator, type Locale } from "../../shared/i18n";

    let { resource, locale, bridge }: {
        resource?: string; locale: Locale; bridge: Awaited<ReturnType<typeof connect>>;
    } = $props();
    const client = $derived(taskClient(bridge));
    const t = $derived(translator(locale));
    const formatter = $derived(new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeZone: "UTC" }));

    async function open(id: string) {
        try { await client.open(id); }
        catch { void bridge.notify({ severity: "error", title: t("actionFailed"), titleMessage: { key: "actionFailed" } }).catch(() => {}); }
    }
    const updatedFormatter = $derived(new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" }));

    async function load(resource: string, signal: AbortSignal) {
        const id = taskResource(resource)?.id;
        if (!id) return null;
        const task = await client.get(id, signal);
        if (!task) return null;
        const [parent, definitions, labels] = await Promise.all([task.parent ? client.get(task.parent, signal) : null, client.statusCatalog(signal), client.labelCatalog(signal)]);
        return { task, parent, definitions, labels };
    }
</script>

<EntityDetails {resource} {load} onRefresh={bridge.onRefresh} onDataChanged={bridge.onVisibleDataChanged}
    loading={t("loading")} empty={t("selectDetails")} failed={t("failed")} retry={t("retry")}>
    {#snippet children({ task, parent, definitions, labels })}
        <ContentHeader variant="inspector" label={t("task")} title={task.title}>
            {#snippet icon()}<ListTodo aria-hidden="true" />{/snippet}
            {#snippet summary()}<EntityBadge label={statusLabel(task.status, definitions, t)} />{/snippet}
            {#snippet actions()}<Button variant="ghost" size="icon" aria-label={t("open")} title={t("open")} onclick={() => open(task.id)}><ArrowUpRight aria-hidden="true" /></Button>{/snippet}
        </ContentHeader>
        <small class="saved-caption">{t("savedSnapshot")}</small>
        <PropertySection title={t("details")}>
        <PropertyList stacked>
            <AttributePresenter label={t("status")} text={statusLabel(task.status, definitions, t)} />
            <AttributePresenter label={t("priority")} text={t(task.priority)} />
            <AttributePresenter label={t("project")} text={task.project || t("noProject")} />
            {#if task.due}
                <AttributePresenter label={t("due")}>
                    {#snippet value()}<DateValue value={task.due} {formatter} />{/snippet}
                </AttributePresenter>
            {:else}<AttributePresenter label={t("due")} text={t("noDue")} />{/if}
            {#if parent}
                <AttributePresenter label={t("parent")}>
                    {#snippet value()}
                        <EntityLink onclick={() => open(parent.id)}>{parent.title}</EntityLink>
                    {/snippet}
                </AttributePresenter>
            {/if}
            {#if task.labelIds.length}
                <AttributePresenter label={t("labels")}>
                    {#snippet value()}<LabelChips labels={labels.filter(label => task.labelIds.includes(label.id))} />{/snippet}
                </AttributePresenter>
            {/if}
            <AttributePresenter label={t("subtasks")} text={task.childCount ?? 0} />
            {#if task.updated}<AttributePresenter label={t("updated")} text={updatedFormatter.format(new Date(task.updated))} />{/if}
        </PropertyList>
        </PropertySection>
        <TaskRelations {client} taskId={task.id} {locale} readOnly onExternalChange={bridge.onVisibleDataChanged} />
        {#if task.notes}
            <PropertySection title={t("notes")}>
                <p class="task-notes-preview">{task.notes}</p>
            </PropertySection>
        {/if}
    {/snippet}
</EntityDetails>

<style>
    .saved-caption { color: var(--muted-foreground); }
    .task-notes-preview { white-space: pre-wrap; overflow-wrap: anywhere; margin: 0; }
</style>
