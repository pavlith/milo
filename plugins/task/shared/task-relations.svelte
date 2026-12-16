<script lang="ts">
    import { untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { SectionHeader } from "@milo-platform/ui/section";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { EntityLink } from "@milo-platform/view/presentation";
    import { ListView, ListItem } from "@milo-platform/view/list";
    import { ResourcePicker, ResourceLink, type ResourcePickerSelection } from "@milo-platform/view/resources";
    import { referenceProviderKey } from "@milo-platform/plugin-ui/integrations";
    import { relationKinds, isTaskRelation, type Relation, type RelationKind, type TaskClient } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, taskId, locale, readOnly = false, disabled = false, onChanged, onExternalChange }: {
        client: TaskClient; taskId: string; locale: Locale; readOnly?: boolean; disabled?: boolean;
        onChanged?: () => void; onExternalChange?: (refresh: () => void) => () => void;
    } = $props();
    const t = $derived(translator(locale));
    const providerLabels = $derived<Record<string, string>>({
        "pavlith.contact/contact": t("contact"), "pavlith.mail/message": t("mail"), "pavlith.drive/entry": t("drive"),
        "pavlith.document/document": t("document"), "pavlith.document/block": t("block"),
        "pavlith.document/collection": t("collection"), "pavlith.document/record": t("record"),
    });
    let relations = $state.raw<Relation[]>([]);
    let form = $state(false);
    let loading = $state(true);
    let busy = $state(false);
    let failed = $state(false);
    let actionFailed = $state(false);
    let read: AbortController | undefined;
    let generation = 0;

    function toggleForm() { form = !form; }

    async function discoverPicker(signal: AbortSignal): Promise<RelationKind[]> {
        return (await client.referenceProviders(signal)).map(referenceProviderKey);
    }

    function pickerLabel(kind: RelationKind) { return isTaskRelation(kind) ? t(kind) : providerLabels[kind] ?? kind; }

    async function searchPicker(kind: RelationKind, term: string, signal: AbortSignal) {
        const items = await client.relationTargets(kind, term, signal);
        return items.filter(item => !isTaskRelation(kind) || item.id !== taskId)
            .map(item => ({ id: item.id, label: item.name || item.id }));
    }

    function chooseTarget({ provider, item }: ResourcePickerSelection<RelationKind>) {
        void change(() => client.addRelation(taskId, provider, { id: item.id, name: item.label }));
    }

    async function reload() {
        read?.abort();
        const request = new AbortController();
        read = request;
        loading = true;
        failed = false;
        try {
            const items = await client.relations(taskId, request.signal);
            if (!request.signal.aborted) relations = items;
        } catch { if (!request.signal.aborted) failed = true; }
        finally { if (!request.signal.aborted) loading = false; }
    }

    $effect(() => {
        taskId;
        untrack(() => { relations = []; form = false; busy = false; actionFailed = false; void reload(); });
        return () => { generation++; read?.abort(); };
    });
    $effect(() => onExternalChange?.(() => { void reload(); }));

    async function change(operation: () => Promise<void>) {
        if (busy || disabled || readOnly || failed || loading) return;
        const current = generation;
        busy = true;
        actionFailed = false;
        try {
            await operation();
            if (current !== generation) return;
            form = false;
            onChanged?.();
            await reload();
        } catch { if (current === generation) actionFailed = true; }
        finally { if (current === generation) busy = false; }
    }

    async function open(relation: Relation) {
        const current = generation;
        actionFailed = false;
        try { await client.openRelation(relation); }
        catch { if (current === generation) actionFailed = true; }
    }
</script>

<section class="task-relations" aria-label={t("relations")}>
    <SectionHeader title={t("relations")} count={loading || failed ? undefined : relations.length}>
        {#snippet actions()}
            {#if !readOnly}
                <Button variant="outline" size="sm" disabled={disabled || busy || loading || failed || relations.length >= 64}
                    onclick={toggleForm}>{t("addRelation")}</Button>
            {/if}
        {/snippet}
    </SectionHeader>
    {#if !readOnly}<small>{t("relationHelp")}</small>{/if}
    {#if actionFailed}<ErrorState message={t("relationActionFailed")} />{/if}
    {#if loading}<LoadingState message={t("loading")} />
    {:else if failed}
        <ErrorState message={t("failed")}>
            {#snippet retry()}<Button variant="outline" size="sm" onclick={reload}>{t("retry")}</Button>{/snippet}
        </ErrorState>
    {:else if !relations.length}<small>{t("noRelations")}</small>{/if}
    {#if !loading && !failed && relations.length}
        <ListView items={relations} keyOf={item => item.id}>
            {#snippet row(relation)}
                <ListItem interactive>
                    {#snippet leading()}<small>{t(relation.kind)}</small>{/snippet}
                    {#if relation.kind === "references"}
                        <ResourceLink label={relation.title} address={relation.target} open={() => void open(relation)} />
                    {:else}<EntityLink onclick={() => open(relation)}>{relation.title}</EntityLink>{/if}
                    {#snippet trailing()}
                        {#if !readOnly}<Button variant="ghost" size="xs" disabled={busy || disabled} aria-label={t("removeRelation") + " · " + relation.title}
                            onclick={() => change(() => client.removeRelation(taskId, relation.id))}>{t("remove")}</Button>{/if}
                    {/snippet}
                </ListItem>
            {/snippet}
        </ListView>
    {/if}
    {#if form && !readOnly}
        {#key taskId}
            <ResourcePicker local={relationKinds} defaultProvider={"related" as RelationKind}
                discover={discoverPicker} load={searchPicker} labelFor={pickerLabel}
                labels={{ type: t("relationKind"), search: t("searchRelation"), find: t("search"), loading: t("loading"),
                    failed: t("relationSearchFailed"), empty: t("noRelationResults"), noProviders: t("noResourceProviders"),
                    retry: t("retry"), cancel: t("cancel") }}
                disabled={disabled || busy || loading || failed} onPick={chooseTarget} onCancel={toggleForm} />
        {/key}
    {/if}
</section>

<style>
    .task-relations { display: grid; align-content: start; gap: var(--milo-space-2); min-inline-size: 0; }
    small { color: var(--muted-foreground); overflow-wrap: anywhere; }
</style>
