<script lang="ts">
    import LabelChips from "./label-chips.svelte";
    import { EntityLink } from "@milo-platform/view/presentation";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { onMount, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { SearchInput } from "@milo-platform/ui/search-input";
    import { ListView, ListItem } from "@milo-platform/view/list";
    import { Board } from "@milo-platform/view/board";
    import { FilterChips, FilterPopover, ValueSelector } from "@milo-platform/view/filters";
    import { CollectionView } from "@milo-platform/plugin-ui/view";
    import { DirectoryToolbar } from "@milo-platform/view/layout";
    import { paged } from "@milo-platform/view/pagination";
    import { filters, builtinStatuses, statusResource, statusLabel, priorities, type Label, type StatusDefinition, type Filters, type Status, type Task, type TaskClient } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, resource = "all", mobile = false, onTitle, onDataChanged }: {
        onDataChanged?: (refresh: () => void) => () => void;
        client: TaskClient; locale: Locale; resource?: string; mobile?: boolean; onTitle?: (value: { en: string; ru: string }) => void;
    } = $props();
    let t = $derived(translator(locale));
    const query = $state<Filters>(untrack(() => ({ ...filters(), status: statusResource(resource) })));
    let layout = $state<"list" | "board">("list");
    let layoutTouched = false;
    const sectionStatus = $derived(statusResource(resource));
    let definitions = $state.raw<StatusDefinition[]>(builtinStatuses);
    let filterOpen = $state(false);
    let filterTrigger = $state<HTMLButtonElement | null>(null);
    let labels = $state.raw<Label[]>([]);
    const activeFilters = $derived([
        ...(query.search.trim() ? [{ id: "search", label: query.search.trim(), clear: () => { query.search = ""; } }] : []),
        ...(query.status !== sectionStatus ? [{ id: "status", label: query.status ? statusLabel(query.status, definitions, t) : t("all"), clear: () => { query.status = sectionStatus; } }] : []),
        ...(query.priority ? [{ id: "priority", label: t(query.priority), clear: () => { query.priority = ""; } }] : []),
        ...(query.labelId ? [{ id: "label", label: labels.find(item => item.id === query.labelId)?.name ?? t("label"), clear: () => { query.labelId = ""; } }] : []),
        ...(query.project ? [{ id: "project", label: query.project, clear: () => { query.project = ""; } }] : []),
    ]);
    function resetFilters() {
        query.search = ""; query.status = sectionStatus; query.priority = ""; query.project = ""; query.labelId = "";
        if (!filterOpen) filterTrigger?.focus();
    }
    function removeFilter(clear: () => void) { clear(); filterTrigger?.focus(); }
    let projects = $state.raw<string[]>([]);
    let warning = $state(false);
    let acting = $state(false);
    const tasks = paged((after, signal) => client.list($state.snapshot(query), after, signal), "", (task: Task) => task.id);
    let statusOptions = $derived(definitions.map(({ id }) => ({ value: id, label: statusLabel(id, definitions, t) })));
    let priorityOptions = $derived(priorities.map((value) => ({ value, label: t(value) })));

    $effect(() => {
        query.search; query.project; query.status; query.priority; query.sort; query.labelId;
        untrack(() => { tasks.invalidate(true); void tasks.refresh(); });
        return () => tasks.invalidate();
    });
    $effect(() => {
        const label = statusResource(resource);
        onTitle?.({ en: label ? statusLabel(label, definitions, translator("en")) : translator("en")("title"),
            ru: label ? statusLabel(label, definitions, translator("ru")) : translator("ru")("title") });
    });

    let catalogRequest = 0;
    async function refreshCatalogs(signal: AbortSignal) {
        const request = ++catalogRequest;
        try {
            const [names, next, nextLabels] = await Promise.all([client.projects(), client.statusCatalog(signal), client.labelCatalog(signal)]);
            if (signal.aborted || request !== catalogRequest) return;
            projects = names;
            definitions = next;
            labels = nextLabels;
            if (query.labelId && !nextLabels.some(item => item.id === query.labelId)) query.labelId = "";
            if (query.project && !names.includes(query.project)) query.project = "";
            if (query.status && query.status !== sectionStatus && !next.some(item => item.id === query.status)) query.status = sectionStatus;
        } catch { if (!signal.aborted && request === catalogRequest) warning = true; }
    }

    onMount(() => {
        const scope = new AbortController();
        void client.preferences(scope.signal).then(value => {
            if (!scope.signal.aborted && !layoutTouched) layout = value.layout;
        }).catch(() => {});
        void refreshCatalogs(scope.signal);
        const release = onDataChanged?.(() => { void refreshCatalogs(scope.signal); void tasks.refresh(); });
        return () => { scope.abort(); release?.(); };
    });

    async function run(operation: () => Promise<void>, refresh = false) {
        if (acting) return;
        acting = true;
        warning = false;
        try {
            await operation();
            if (refresh) await tasks.refresh();
        } catch { warning = true; }
        finally { acting = false; }
    }
    const change = (task: Task, next: Status) => void run(() => client.status(task, next), true);
</script>

<section class={["plugin-page plugin-stack", mobile && "plugin-mobile"]} aria-label={t("title")}>
    <CollectionView page={tasks} loading={t("loading")} failed={t("failed")} empty={t("empty")} searching={activeFilters.length > 0} noResults={t("noResults")}
        next={tasks.next ? { label: t("more"), load: tasks.more } : undefined}>
        {#snippet toolbar()}
            {#if mobile}
                <DirectoryToolbar label={t("title")} search={filterInput} primary={commands} />
                <DirectoryToolbar label={t("filters")} primary={filterFields} view={viewFields} />
            {:else}
                <DirectoryToolbar label={t("actions")} primary={commands} filters={directoryFilters} view={viewFields} />
                <FilterChips label={t("filters")} filters={activeFilters} removeLabel={label => t("removeFilter") + " · " + label}
                    resetLabel={t("resetFilters")} reset={resetFilters} onRemove={removeFilter} />
            {/if}
            {#if warning}<ErrorState message={t("actionFailed")} />{/if}
        {/snippet}
        {#snippet retry()}<Button variant="outline" onclick={tasks.retry}>{t("retry")}</Button>{/snippet}
        {#if layout === "board" && tasks.items.length}
            <Board columns={statusOptions.filter(({ value }) => !query.status || query.status === value)}
                items={tasks.items} columnOf={(task) => task.status} keyOf={(task) => task.id} card={item} label={t("board")} showCounts empty={t("empty")} />
        {:else if tasks.items.length}
            <ListView items={tasks.items} keyOf={(task) => task.id} aria-label={t("title")}>
                {#snippet row(task)}
                    <ListItem class="plugin-list-row" interactive>{@render item(task)}</ListItem>
                {/snippet}
            </ListView>
        {/if}
    </CollectionView>
</section>
{#snippet item(task: Task)}
    {#if mobile}
        <Button class="plugin-grow" variant="ghost" onclick={() => run(() => client.open(task.id))}>{task.title}</Button>
    {:else}
        <EntityLink class="plugin-grow" onclick={() => run(() => client.open(task.id))}>{task.title}</EntityLink>
    {/if}
    <small>{[task.project, t(task.priority), task.due ? new Intl.DateTimeFormat(locale, { timeZone: "UTC" }).format(new Date(task.due)) : ""].filter(Boolean).join(" · ")}</small>
    <LabelChips labels={labels.filter(label => task.labelIds.includes(label.id))} />
    <ValueSelector label={t("status")} value={task.status} options={statusOptions} disabled={acting} change={(status) => change(task, status)} />
{/snippet}

{#snippet filterInput()}
    <SearchInput value={query.search} label={t(mobile ? "search" : "filterInView")} clearLabel={t("clear")} maxlength={192}
        change={(value) => { query.search = value; }} />
{/snippet}
{#snippet commands()}
    <Button variant="primary" onclick={() => run(() => client.create())}>{t("new")}</Button>
    <Button variant="ghost" disabled={tasks.loading} onclick={() => tasks.refresh()}>{t("refresh")}</Button>
{/snippet}

{#snippet filterFields()}
    <ValueSelector label={t("status")} value={query.status} change={(value) => { query.status = value; }}
        options={[{ value: "", label: t("all") }, ...statusOptions]} />
    <ValueSelector label={t("priority")} value={query.priority} change={(value) => { query.priority = value; }}
        options={[{ value: "", label: t("all") }, ...priorityOptions]} />
    {#if labels.length}
        <ValueSelector label={t("label")} value={query.labelId} change={(value) => { query.labelId = value; }}
            options={[{ value: "", label: t("all") }, ...labels.map(({ id, name }) => ({ value: id, label: name }))]} />
    {/if}
    {#if projects.length}
        <ValueSelector label={t("project")} value={query.project} change={(value) => { query.project = value; }}
            options={[{ value: "", label: t("all") }, ...projects.map((name) => ({ value: name, label: name }))]} />
    {/if}
{/snippet}
{#snippet directoryFilters()}
    <FilterPopover bind:open={filterOpen} bind:ref={filterTrigger} label={t("filters")} count={activeFilters.length}>
        {@render filterInput()}
        {@render filterFields()}
        {#if activeFilters.length}<Button variant="outline" onclick={resetFilters}>{t("resetFilters")}</Button>{/if}
    </FilterPopover>
{/snippet}
{#snippet viewFields()}
    <ValueSelector label={t("view")} value={layout} change={(value) => { layoutTouched = true; layout = value; }}
        options={[{ value: "list", label: t("list") }, { value: "board", label: t("board") }]} />
    <ValueSelector label={t("sort")} value={query.sort} change={(value) => { query.sort = value; }}
        options={[{ value: "title", label: t("name") }, { value: "due", label: t("due") }, { value: "priority", label: t("priority") }]} />
{/snippet}
