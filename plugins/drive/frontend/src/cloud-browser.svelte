<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { EntityActionMenu } from "@milo-platform/ui/action-menu";
    import { SearchInput } from "@milo-platform/ui/search-input";
    import { FilterButton, ValueSelector } from "@milo-platform/view/filters";
    import { ListView, ListItem } from "@milo-platform/view/list";
    import { CollectionView } from "@milo-platform/plugin-ui/view";
    import Thumbnail from "./thumbnail.svelte";
    import { Breadcrumbs } from "@milo-platform/ui/breadcrumbs";
    import FileOperation from "../../shared/file-operation.svelte";
    import { entryActions, errorLabel, resourceKey } from "../../shared/desktop-presentation";
    import { createTableColumns, DataTable, TableText, TableToolbar, type ColumnStorage, type TableColumn } from "@milo-platform/view/table";
    import { DateValue, EntityLabel, EntityLink } from "@milo-platform/view/presentation";
    import { paged } from "@milo-platform/view/pagination";
    import { sizeLabel, type Entry, type PathItem } from "../../shared/client";
    import { desktopClient, cloudTrash, cloudShared, cloudRecent, isCloud, rootFor, type Bridge, type Preferences, type Layout } from "../../shared/desktop-client";
    import { translator, type Locale } from "../../shared/i18n";
    import FileIcon from "@lucide/svelte/icons/file";
    import FolderIcon from "@lucide/svelte/icons/folder";

    let { bridge, locale, resource, columnStorage }: {
        bridge: Bridge; locale: Locale; resource: string; columnStorage?: ColumnStorage;
    } = $props();
    const client = untrack(() => desktopClient(bridge));
    let t = $derived(translator(locale));
    let sortKey = $state("name");
    let foldersFirst = $state(true);
    let search = $state("");
    let global = $state(false);
    let layout = $state<Layout>("table");
    const layouts: readonly Layout[] = ["table", "list", "grid"];
    let path = $state.raw<PathItem[]>([]);
    const cloud = $derived(isCloud(resource));
    const trash = $derived(resource === "trash" || resource === cloudTrash);
    let error = $state("");
    let operations: FileOperation;
    let prefs = $state.raw<Preferences>();
    const writable = $derived(!trash && resource !== cloudShared && resource !== cloudRecent);
    const cloudSearch = $derived(cloud && writable && global && !!search.trim());
    const tableId = $derived(cloud ? "drive.cloud" : "drive.local");
    const schema = $derived<TableColumn[]>([
        { id: "name", title: t("name"), sortable: !cloudSearch, hideable: false },
        { id: "size", title: t("size"), sortable: !cloudSearch, align: "end" },
        { id: "type", title: t("type"), sortable: !cloud },
        { id: "created", title: t("created"), sortable: !cloudSearch },
        { id: "updated", title: t("updated"), sortable: !cloudSearch },
    ]);
    const columns = $derived(createTableColumns(tableId, () => schema, columnStorage));
    const selectedSort = $derived(columns.sort);
    const serverSort = $derived(selectedSort && !(cloud && selectedSort.column === "type") ? (selectedSort.direction === "descending" ? "-" : "") + selectedSort.column : sortKey);
    const dateFormat = $derived(new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" }));
    const entries = paged(async (after, signal) => {
        const result = await client.list({ resource, after, sort: serverSort, mixed: !foldersFirst,
            search: cloud && !cloudSearch ? undefined : search, global: cloud ? cloudSearch : global && !trash }, signal);
        if (!after && !signal.aborted) path = result.path;
        return result;
    }, "", (entry: Entry) => entry.id);
    const rows = $derived(cloud && !cloudSearch && search.trim() ? entries.items.filter(entry =>
        entry.name.toLocaleLowerCase(locale).includes(search.trim().toLocaleLowerCase(locale))) : entries.items);
    $effect(() => {
        resource; serverSort; foldersFirst; cloudSearch; if (!cloud || cloudSearch) { search; global; }
        untrack(() => { entries.invalidate(true); void entries.refresh(); });
        return () => entries.invalidate();
    });
    $effect(() => {
        const id = resource;
        const key = resourceKey(id);
        if (key) client.title(t(key), "folder");
        else {
            const scope = new AbortController();
            void client.entry(id, scope.signal).then(entry => {
                if (!scope.signal.aborted) client.title(entry.name, "folder");
            }).catch(() => {});
            return () => scope.abort();
        }
    });
    async function open(entry: Entry) {
        if (entry.trashed) return;
        error = "";
        try {
            await client.open(entry.id);
        } catch (cause) { error = errorLabel(cause, t); }
    }
    function actions(entry: Entry) {
        return entryActions(entry, t, op => operations.show(op, [entry]),
            () => void open(entry),
            entry.kind === "file" ? () => void download(entry) : undefined);
    }
    async function download(entry: Entry) {
        error = "";
        try { await client.beginTransfer("download", entry.id); }
        catch (cause) { error = errorLabel(cause, t); }
    }
    async function upload() {
        error = "";
        try { await client.beginTransfer("uploadFiles", resource); }
        catch (cause) { error = errorLabel(cause, t); }
    }
    onMount(() => {
        const scope = new AbortController();
        const loadPrefs = () => void client.preferences(scope.signal).then(value => {
            if (!scope.signal.aborted) {
                if (!prefs || prefs.layout !== value.layout) layout = value.layout;
                prefs = value;
                foldersFirst = value.foldersFirst;
            }
        }).catch(() => {});
        loadPrefs();
        const release = bridge.onDataChanged(() => { void entries.refresh(); loadPrefs(); });
        const refresh = bridge.onRefresh(() => { void entries.refresh(); });
        return () => { scope.abort(); release(); refresh(); };
    });
    function refresh() { void entries.refresh(); }
    function changeLayout(value: Layout) {
        layout = value;
    }
</script>

<section class="plugin-page plugin-stack" aria-label={t("title")}>
    <Breadcrumbs label={t("title")} collapseAfter={4} collapsedLabel={t("showPath")} items={[
        { id: rootFor(resource), label: t(cloud ? "yandex" : "localFiles"), current: resource === rootFor(resource),
            navigate: () => { void client.open(rootFor(resource)); } },
        ...(!trash ? path.map(item => ({ id: item.id, label: item.name, current: item.id === resource,
            navigate: () => { void client.open(item.id); } })) : []),
        ...(resourceKey(resource) && resource !== rootFor(resource) ? [{ id: resource, label: t(resourceKey(resource)!), current: true }] : []),
    ]} />
    <TableToolbar label={t("view")} actions={refreshAction} filters={searchControl} view={viewControl}
        columns={layout === "table" ? { columns, title: t("columns"), resetLabel: t("resetColumns"),
            moveLabel: (title) => t("moveColumn") + " · " + title, hint: t("moveColumnHint") } : undefined} />
    {#if writable}
        <div class="plugin-row">
            <Button variant="outline" onclick={() => operations.show("mkdir", [], resource)}>{t("newFolder")}</Button>
            <Button variant="outline" onclick={upload}>{t("uploadFiles")}</Button>
        </div>
    {/if}
    {#if error}<ErrorState message={error} />{/if}
    {#if layout === "table"}
    <DataTable {tableId} items={rows} columns={columns.visible} keyOf={(entry) => entry.id}
        minWidth="32rem" aria-label={t("title")} sort={cloudSearch ? undefined : selectedSort} sortBy={columns.sortBy}
        page={{ page: entries, loading: t("loading"), failed: t("failed"), empty: t("empty"),
            searching: !!search.trim(), noResults: t(cloudSearch && entries.next ? "searchMoreHint" : "noResults"),
            retry: retryEntries, feedbackAfter: true,
            next: entries.next ? { label: t(cloudSearch ? "continueSearch" : "more"), load: entries.more } : undefined }}
        actions={{ label: t("actions"), render: rowActions }}>
        {#snippet cell(entry, column)}
            {#if column.id === "name"}
                {@render nameCell(entry)}
            {:else if column.id === "size"}
                <TableText value={entry.kind === "file" ? sizeLabel(entry.size, locale) : undefined} />
            {:else if column.id === "type"}
                <TableText value={entry.kind === "folder" ? t("folder") : entry.mime} />
            {:else if column.id === "created"}
                {#if entry.created}<DateValue value={entry.created} formatter={dateFormat} />{/if}
            {:else if column.id === "updated"}
                <DateValue value={entry.updated} formatter={dateFormat} />
            {/if}
        {/snippet}
    </DataTable>
    {:else}
        <CollectionView page={entries} loading={t("loading")} failed={t("failed")} empty={t("empty")}
            searching={!!search.trim()} noResults={t(cloudSearch && entries.next ? "searchMoreHint" : "noResults")} retry={retryEntries}
            next={entries.next ? { label: t(cloudSearch ? "continueSearch" : "more"), load: entries.more } : undefined}>
            {#if layout === "grid"}
                <div class="drive-grid">
                    {#each rows as entry (entry.id)}
                        <article class="drive-tile">
                            {#if entry.trashed}
                                <Thumbnail {client} {entry} enabled={false} />
                            {:else}
                                <button type="button" class="drive-tile-preview" aria-label={t("open") + " · " + entry.name}
                                    onclick={() => open(entry)}>
                                    <Thumbnail {client} {entry} enabled={prefs?.images ?? true} />
                                </button>
                            {/if}
                            <div class="drive-tile-info">
                                <div class="drive-tile-name">{@render nameCell(entry)}</div>
                                {@render rowActions(entry)}
                            </div>
                            <small>{entry.kind === "folder" ? t("folder") : sizeLabel(entry.size, locale)}</small>
                        </article>
                    {/each}
                </div>
            {:else}
            <ListView items={rows} keyOf={entry => entry.id}>
                {#snippet row(entry)}
                    <ListItem class="plugin-list-row">
                        {@render nameCell(entry)}
                        {#if entry.kind === "file"}<small>{sizeLabel(entry.size, locale)}</small>{/if}
                        {@render rowActions(entry)}
                    </ListItem>
                {/snippet}
            </ListView>
            {/if}
        </CollectionView>
    {/if}
</section>
<FileOperation bind:this={operations} {bridge} {client} {t} confirmTrash={prefs?.confirmTrash} />
{#snippet rowActions(entry: Entry)}<EntityActionMenu label={t("actions") + " · " + entry.name} actions={actions(entry)} />{/snippet}
{#snippet refreshAction()}<Button variant="ghost" onclick={refresh}>{t("refresh")}</Button>{/snippet}
{#snippet retryEntries()}<Button variant="outline" onclick={entries.retry}>{t("retry")}</Button>{/snippet}

{#snippet nameCell(entry: Entry)}
    {#if entry.trashed}
                    <EntityLabel name={entry.name} />
                {:else}
                <EntityLink onclick={() => open(entry)}>
                    <EntityLabel name={entry.name}>
                        {#snippet icon()}
                            {#if entry.kind === "folder"}<FolderIcon aria-hidden="true" />
                            {:else}<FileIcon aria-hidden="true" />{/if}
                        {/snippet}
                    </EntityLabel>
                </EntityLink>
                {/if}
{/snippet}
{#snippet searchControl()}<SearchInput value={search} label={t(cloud && global && writable ? "searchAll" : cloud ? "filterLoaded" : "filterInView")} clearLabel={t("clear")} maxlength={192} change={value => { search = value; }} />
    {#if writable}<FilterButton label={t("searchAll")} active={global} onclick={() => { global = !global; }} />{/if}
{/snippet}
{#snippet viewControl()}<ValueSelector label={t("view")} value={layout}
    options={layouts.map(value => ({ value, label: t(value) }))} change={changeLayout} />{/snippet}

<style>
    .drive-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 10rem), 1fr)); gap: var(--milo-space-3); }
    .drive-tile { min-inline-size: 0; display: grid; gap: var(--milo-space-1); padding: var(--milo-space-2);
        border: 1px solid var(--milo-border, currentColor); border-radius: 0.5rem; }
    .drive-tile-preview { display: block; inline-size: 100%; padding: 0; border: 0; background: transparent; color: inherit; cursor: pointer; }
    .drive-tile-preview:focus-visible { outline: 2px solid currentColor; outline-offset: 2px; }
    .drive-tile-info { display: flex; align-items: center; justify-content: space-between; gap: var(--milo-space-1); min-inline-size: 0; }
    .drive-tile-name { min-inline-size: 0; overflow-wrap: anywhere; }
    .drive-tile small { overflow-wrap: anywhere; }
</style>
