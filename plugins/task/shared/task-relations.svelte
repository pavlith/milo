<script lang="ts">
    import { untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { SectionHeader } from "@milo-platform/ui/section";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { EntityLink } from "@milo-platform/view/presentation";
    import { ListView, ListItem } from "@milo-platform/view/list";
    import { ValueSelector } from "@milo-platform/view/filters";
    import { referenceProviderKey, type ReferenceProvider } from "@milo-platform/plugin-ui/integrations";
    import { relationKinds, isTaskRelation, type Relation, type RelationKind, type RelationTarget, type TaskClient } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, taskId, locale, readOnly = false, disabled = false, onChanged, onExternalChange }: {
        client: TaskClient; taskId: string; locale: Locale; readOnly?: boolean; disabled?: boolean;
        onChanged?: () => void; onExternalChange?: (refresh: () => void) => () => void;
    } = $props();
    const t = $derived(translator(locale));
    let providers = $state.raw<ReferenceProvider[]>([]);
    let discovering = $state(false);
    let discovery: AbortController | undefined;
    const providerLabels = $derived<Record<string, string>>({
        "pavlith.contact/contact": t("contact"), "pavlith.mail/message": t("mail"), "pavlith.drive/entry": t("drive"),
        "pavlith.document/document": t("document"), "pavlith.document/block": t("block"),
        "pavlith.document/collection": t("collection"), "pavlith.document/record": t("record"),
    });
    const options = $derived<{ value: RelationKind; label: string }[]>([
        ...relationKinds.map(value => ({ value, label: t(value) })),
        ...providers.map(provider => {
            const value = referenceProviderKey(provider);
            return { value, label: providerLabels[value] ?? value };
        }),
    ]);
    let relations = $state.raw<Relation[]>([]);
    let targets = $state.raw<RelationTarget[]>([]);
    let kind = $state<RelationKind>("related");
    let search = $state("");
    let form = $state(false);
    let loading = $state(true);
    let searching = $state(false);
    let searched = $state(false);
    let busy = $state(false);
    let failed = $state(false);
    let actionFailed = $state(false);
    let searchFailed = $state(false);
    let read: AbortController | undefined;
    let lookup: AbortController | undefined;
    let generation = 0;

    async function toggleForm() {
        form = !form;
        resetSearch();
        discovery?.abort();
        discovering = false;
        if (!form) return;
        providers = [];
        kind = "related";
        const request = new AbortController();
        discovery = request;
        discovering = true;
        try {
            const found = await client.referenceProviders(request.signal);
            if (!request.signal.aborted) providers = found;
        } catch { if (!request.signal.aborted) searchFailed = true; }
        finally { if (discovery === request) discovering = false; }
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

    function resetSearch() {
        lookup?.abort();
        targets = [];
        searched = false;
        searching = false;
        searchFailed = false;
    }

    $effect(() => {
        taskId;
        untrack(() => { relations = []; form = false; resetSearch(); void reload(); });
        return () => { generation++; read?.abort(); lookup?.abort(); discovery?.abort(); };
    });
    $effect(() => onExternalChange?.(() => { void reload(); }));

    async function find() {
        const term = search.trim();
        if (!term || disabled || busy || readOnly) return;
        resetSearch();
        const request = new AbortController();
        lookup = request;
        const chosen = kind;
        searching = true;
        try {
            const items = await client.relationTargets(chosen, term, request.signal);
            if (request.signal.aborted) return;
            targets = items.filter(item => !isTaskRelation(chosen) || item.id !== taskId);
            searched = true;
        } catch { if (!request.signal.aborted) searchFailed = true; }
        finally { if (!request.signal.aborted) searching = false; }
    }

    async function change(operation: () => Promise<void>) {
        if (busy || disabled || readOnly || failed || loading) return;
        const current = generation;
        busy = true;
        actionFailed = false;
        try {
            await operation();
            if (current !== generation) return;
            form = false;
            resetSearch();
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
                    <EntityLink onclick={() => open(relation)}>{relation.title}</EntityLink>
                    {#snippet trailing()}
                        {#if !readOnly}<Button variant="ghost" size="xs" disabled={busy || disabled} aria-label={t("removeRelation") + " · " + relation.title}
                            onclick={() => change(() => client.removeRelation(taskId, relation.id))}>{t("remove")}</Button>{/if}
                    {/snippet}
                </ListItem>
            {/snippet}
        </ListView>
    {/if}
    {#if form && !readOnly}
        <form class="task-relations" onsubmit={event => { event.preventDefault(); void find(); }}>
            <ValueSelector label={t("relationKind")} value={kind} options={options} disabled={disabled || busy || discovering} change={value => { kind = value; resetSearch(); }} />
            <Input type="text" value={search} maxlength={192} aria-label={t("search")} placeholder={t("searchRelation")}
                disabled={disabled || busy} oninput={event => { search = event.currentTarget.value; resetSearch(); }} />
            <div class="relation-actions">
                <Button type="submit" variant="outline" disabled={disabled || busy || discovering || searching || !search.trim()}>{t("search")}</Button>
                <Button variant="ghost" disabled={busy} onclick={toggleForm}>{t("cancel")}</Button>
            </div>
            {#if searching || discovering}<LoadingState message={t("loading")} />
            {:else if searchFailed}<ErrorState message={t("relationSearchFailed")} />
            {:else if searched && !targets.length}<small>{t("noResults")}</small>
            {:else if targets.length}
                <ListView items={targets} keyOf={item => item.id}>
                    {#snippet row(target)}
                        <ListItem interactive>
                            <Button variant="ghost" disabled={disabled || busy || loading || failed} onclick={() => change(() => client.addRelation(taskId, kind, target))}>
                                {target.name || target.id}
                            </Button>
                        </ListItem>
                    {/snippet}
                </ListView>
            {/if}
        </form>
    {/if}
</section>

<style>
    .task-relations { display: grid; align-content: start; gap: var(--milo-space-2); min-inline-size: 0; }
    .relation-actions { display: flex; flex-wrap: wrap; gap: var(--milo-space-2); }
    small { color: var(--muted-foreground); overflow-wrap: anywhere; }
</style>
