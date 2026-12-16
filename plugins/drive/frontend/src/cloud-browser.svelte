<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import type { HTMLButtonAttributes } from "svelte/elements";
    import { fileIcon } from "../../shared/file-icon";
    import { EntityActionMenu } from "@milo-platform/ui/action-menu";
    import { SearchInput } from "@milo-platform/ui/search-input";
    import { FilterChips, FilterPopover } from "@milo-platform/view/filters";
    import { DirectoryToolbar } from "@milo-platform/view/layout";
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { batchLimit, startDriveDrag, acceptDriveDrag, readDriveDrag, planDriveDrop } from "../../shared/drag";
    import { ListView, ListItem } from "@milo-platform/view/list";
    import { CollectionView } from "@milo-platform/plugin-ui/view";
    import Thumbnail from "./thumbnail.svelte";
    import { Breadcrumbs } from "@milo-platform/ui/breadcrumbs";
    import FileOperation from "../../shared/file-operation.svelte";
    import { entryActions, errorLabel, resourceKey } from "../../shared/desktop-presentation";
    import { createTableColumns, DataTable, TableText, type ColumnStorage, type TableColumn } from "@milo-platform/view/table";
    import { DateValue, EntityLabel } from "@milo-platform/view/presentation";
    import { paged } from "@milo-platform/view/pagination";
    import { SelectionCheckbox, SelectionToolbar } from "@milo-platform/view/selection-toolbar";
    import { toggleSelection, selectPage, resolveSelection } from "@milo-platform/view/selection";
    import { sizeLabel, type Entry, type PathItem, type Directory } from "../../shared/client";
    import { desktopClient, cloudTrash, cloudShared, cloudRecent, isCloud, rootFor, type Bridge, type Preferences, type Layout, type Operation, type DesktopList, defaultDriveColumns } from "../../shared/desktop-client";
    import { translator, type Locale } from "../../shared/i18n";
    import FolderPlusIcon from "@lucide/svelte/icons/folder-plus";
    import UploadIcon from "@lucide/svelte/icons/upload";
    import FolderIcon from "@lucide/svelte/icons/folder";
    import RefreshIcon from "@lucide/svelte/icons/refresh-cw";
    import CheckSquareIcon from "@lucide/svelte/icons/square-check";

    let { bridge, locale, resource, columnStorage }: {
        bridge: Bridge; locale: Locale; resource: string; columnStorage?: ColumnStorage;
    } = $props();
    const client = untrack(() => desktopClient(bridge));
    let t = $derived(translator(locale));
    let sortKey = $state("name");
    let foldersFirst = $state(true);
    let search = $state("");
    let global = $state(false);
    let filterOpen = $state(false);
    let filterTrigger = $state<HTMLButtonElement | null>(null);
    let selectMode = $state(false);
    let path = $state.raw<PathItem[]>([]);
    const cloud = $derived(isCloud(resource));
    const trash = $derived(resource === "trash" || resource === cloudTrash);
    let error = $state("");
    let operations: FileOperation;
    let selected = $state.raw<string[]>([]);
    let dropFolder = $state("");
    let dropCurrent = $state(false);
    let prefs = $state.raw<Preferences>();
    const layout = $derived<Layout>(prefs?.layout ?? "table");
    const writable = $derived(!trash && resource !== cloudShared && resource !== cloudRecent);
    const cloudSearch = $derived(cloud && writable && global && !!search.trim());
    const filters = $derived([
        ...(search.trim() ? [{ id: "search", label: search.trim(), clear: () => { search = ""; } }] : []),
        ...(writable && global ? [{ id: "scope", label: t("searchAll"), clear: () => { global = false; } }] : []),
    ]);
    function resetFilters() { search = ""; global = false; if (!filterOpen) filterTrigger?.focus(); }
    function clearFilter(clear: () => void) { clear(); filterTrigger?.focus(); }
    function toggleSelectMode() { selectMode = !selectMode; if (!selectMode) selected = []; }
    const tableId = $derived(cloud ? "drive.cloud" : "drive.local");
    const schema = $derived<TableColumn[]>((prefs?.columns ?? defaultDriveColumns).map(id => ({
        id, title: t(id), sortable: !cloudSearch && !(cloud && id === "type"),
        ...(id === "name" ? { hideable: false, width: "40%" } : {}),
        ...(id === "size" ? { align: "end" as const, width: "7rem" } : {}),
        ...(id === "type" ? { width: "8rem" } : {}),
    })));
    // Keep sorting as an immediate browser action; visibility and order
    // are owned by Drive preferences, not by per-surface column overrides.
    const sortStorage: ColumnStorage = {
        read: id => {
            const saved = columnStorage?.read(id);
            return saved ? { version: 1, order: [], hidden: [], sort: saved.sort } : undefined;
        },
        write: (id, value) => columnStorage?.write(id, value ? { version: 1, order: [], hidden: [], sort: value.sort } : null),
    };
    const columns = $derived(createTableColumns(tableId, () => schema, sortStorage));
    const selectedSort = $derived(columns.sort);
    const serverSort = $derived(selectedSort && schema.some(column => column.id === selectedSort.column && column.sortable) ?
        (selectedSort.direction === "descending" ? "-" : "") + selectedSort.column : sortKey);
    const dateFormat = $derived(new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" }));
    const snapshots = new Map<string, string>();
    let probeIndex = 0;
    let viewEpoch = 0;
    let probe: AbortController | undefined;
    function listInput(after: string): DesktopList {
        return { resource, after, sort: serverSort, mixed: !foldersFirst,
            search: cloud && !cloudSearch ? undefined : search, global: cloud ? cloudSearch : global && !trash };
    }
    function pageSignature(result: Directory) {
        return JSON.stringify([result.path, result.next, result.items.map(item => [
            item.id, item.parent, item.name, item.kind, item.size, item.mime, item.updated,
            item.created, item.revision, item.version, item.trashed, item.publicURL,
        ])]);
    }
    const entries = paged(async (after, signal) => {
        const result = await client.list(listInput(after), signal);
        if (!signal.aborted) {
            if (!after) { path = result.path; snapshots.clear(); }
            snapshots.set(after, pageSignature(result));
        }
        return result;
    }, "", (entry: Entry) => entry.id);

    async function checkExternalChanges() {
        if (document.hidden || !cloud || cloudSearch || entries.loading || !entries.loaded || probe ||
            dropFolder || dropCurrent || !snapshots.size) return;
        const request = new AbortController();
        probe = request;
        const epoch = viewEpoch;
        const cursors = [...snapshots.keys()];
        const cursor = cursors[probeIndex++ % cursors.length];
        const previous = snapshots.get(cursor);
        try {
            const result = await client.list(listInput(cursor), request.signal);
            if (!request.signal.aborted && epoch === viewEpoch && !entries.loading &&
                snapshots.get(cursor) === previous && pageSignature(result) !== previous) {
                await entries.refresh();
            }
        } catch { /* Keep the last good listing; manual refresh reports errors. */ }
        finally { if (probe === request) probe = undefined; }
    }
    const rows = $derived(cloud && !cloudSearch && search.trim() ? entries.items.filter(entry =>
        entry.name.toLocaleLowerCase(locale).includes(search.trim().toLocaleLowerCase(locale))) : entries.items);
    const visiblePage = $derived({ items: rows, loaded: entries.loaded, loading: entries.loading,
        failed: entries.failed, operation: entries.operation });
    const directoryEmpty = $derived(entries.loaded && !entries.loading && !entries.failed && !rows.length && !entries.next);
    const selectedEntries = $derived(resolveSelection(rows, selected, entry => entry.id));
    $effect(() => {
        bridge.setViewSelection(selectedEntries.length === 1 ? selectedEntries[0].id : undefined);
        return () => bridge.setViewSelection(undefined);
    });
    const canMutate = $derived(selectedEntries.length > 0 && selectedEntries.every(entry => !entry.trashed));
    const canRestore = $derived(selectedEntries.length > 0 && selectedEntries.every(entry => entry.trashed));
    $effect(() => {
        resource; search; global;
        selected = [];
    });
    $effect(() => {
        const available = new Set(rows.map(entry => entry.id));
        const retained = selected.filter(id => available.has(id));
        if (retained.length !== selected.length) selected = retained;
    });
    $effect(() => {
        resource; serverSort; foldersFirst; cloudSearch; if (!cloud || cloudSearch) { search; global; }
        untrack(() => {
            viewEpoch++; probe?.abort(); snapshots.clear(); probeIndex = 0;
            entries.invalidate(true); void entries.refresh();
        });
        return () => { viewEpoch++; probe?.abort(); entries.invalidate(); };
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
    function batch(operation: Operation) {
        if (selectedEntries.length) operations.show(operation, [...selectedEntries]);
    }
    function dragTarget(node: HTMLElement, entry: Entry) {
        let item = entry;
        function update(next: Entry) { item = next; node.draggable = !item.trashed; }
        update(entry);
        const start = (event: DragEvent) => {
            if (item.trashed) { event.preventDefault(); return; }
            startDriveDrag(event, (selected.includes(item.id) ? selectedEntries : [item]).filter(value => !value.trashed).map(value => value.id));
        };
        const over = (event: DragEvent) => {
            if (item.kind === "folder" && !item.trashed && acceptDriveDrag(event)) {
                dropCurrent = false;
                dropFolder = item.id;
                event.stopPropagation();
            }
        };
        const leave = (event: DragEvent) => {
            if (event.relatedTarget instanceof Node && node.contains(event.relatedTarget)) return;
            if (dropFolder === item.id) dropFolder = "";
        };
        const drop = (event: DragEvent) => {
            if (item.kind !== "folder" || item.trashed || !acceptDriveDrag(event)) return;
            event.stopPropagation();
            dropFolder = "";
            const ids = readDriveDrag(event.dataTransfer);
            if (ids.length) void moveDropped(ids, item.id, event.ctrlKey);
        };
        const end = () => { dropFolder = ""; };
        node.addEventListener("dragstart", start);
        node.addEventListener("dragover", over);
        node.addEventListener("dragleave", leave);
        node.addEventListener("drop", drop);
        node.addEventListener("dragend", end);
        return { update, destroy() {
            node.removeEventListener("dragstart", start);
            node.removeEventListener("dragover", over);
            node.removeEventListener("dragleave", leave);
            node.removeEventListener("drop", drop);
            node.removeEventListener("dragend", end);
        } };
    }
    // The directory itself is a drop target, including an empty directory.
    function currentDropTarget(node: HTMLElement) {
        const over = (event: DragEvent) => {
            if (!writable || cloudSearch || event.defaultPrevented || !acceptDriveDrag(event)) return;
            dropFolder = "";
            dropCurrent = true;
        };
        const leave = (event: DragEvent) => {
            if (!(event.relatedTarget instanceof Node) || !node.contains(event.relatedTarget)) dropCurrent = false;
        };
        const drop = (event: DragEvent) => {
            dropCurrent = false;
            if (!writable || cloudSearch || event.defaultPrevented || !acceptDriveDrag(event)) return;
            event.stopPropagation();
            const ids = readDriveDrag(event.dataTransfer);
            if (ids.length) void moveDropped(ids, resource, event.ctrlKey);
        };
        const end = () => { dropCurrent = false; };
        node.addEventListener("dragover", over);
        node.addEventListener("dragleave", leave);
        node.addEventListener("drop", drop);
        node.addEventListener("dragend", end);
        return { destroy() {
            node.removeEventListener("dragover", over);
            node.removeEventListener("dragleave", leave);
            node.removeEventListener("drop", drop);
            node.removeEventListener("dragend", end);
        } };
    }
    async function moveDropped(ids: string[], target: string, copy = false) {
        error = "";
        try {
            const plan = await planDriveDrop(client, ids, target, copy);
            if (plan.entries.length) operations.show(plan.operation, plan.entries, target);
        } catch (cause) { error = errorLabel(cause, t); }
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
                prefs = value;
                foldersFirst = value.foldersFirst;
            }
        }).catch(() => {});
        loadPrefs();
        const release = bridge.onDataChanged(() => { void entries.refresh(); loadPrefs(); });
        const refresh = bridge.onRefresh(() => { void entries.refresh(); });
        const timer = setInterval(() => { void checkExternalChanges(); }, 30000);
        return () => { scope.abort(); probe?.abort(); release(); refresh(); clearInterval(timer); };
    });
    function refresh() { void entries.refresh(); }
    const allSelected = $derived(rows.length > 0 && selected.length === Math.min(rows.length, batchLimit));
    function togglePage() { selected = allSelected ? [] : selectPage(rows, entry => entry.id, batchLimit); }
</script>

<section class="plugin-page plugin-stack drive-directory" class:drop-target={dropCurrent} use:currentDropTarget aria-label={t("title")}>
    <Breadcrumbs label={t("title")} collapseAfter={4} collapsedLabel={t("showPath")} items={[
        { id: rootFor(resource), label: t(cloud ? "yandex" : "localFiles"), current: resource === rootFor(resource),
            navigate: () => { void client.open(rootFor(resource)); } },
        ...(!trash ? path.map(item => ({ id: item.id, label: item.name, current: item.id === resource,
            navigate: () => { void client.open(item.id); } })) : []),
        ...(resourceKey(resource) && resource !== rootFor(resource) ? [{ id: resource, label: t(resourceKey(resource)!), current: true }] : []),
    ]} />
    {#if writable || layout !== "table"}
        <DirectoryToolbar label={t("actions")} primary={writable ? primaryActions : undefined}
            filters={layout !== "table" ? directoryFilters : undefined} actions={layout !== "table" ? directoryActions : undefined} />
    {/if}
    {#if filters.length}<FilterChips label={t("filters")} {filters} removeLabel={label => t("removeFilter") + " · " + label}
        resetLabel={t("resetFilters")} reset={resetFilters} onRemove={clearFilter} />{/if}
    {#if error}<ErrorState message={error} />{/if}
    {#if selectMode}
        <div class="drive-selection">
            <SelectionToolbar label={t("actions")} count={selectedEntries.length} limit={batchLimit}
                selectedLabel={count => t("selectedItems") + ": " + count} selectLabel={t("selectAll")} clearLabel={t("clearSelection")}
                selectPage={() => { selected = selectPage(rows, entry => entry.id, batchLimit); }}
                clear={() => { selected = []; }} pageAvailable={rows.length > 0} disabled={entries.loading}
                actions={batchActions} />
        </div>
    {/if}
    {#if layout === "table"}
    <DataTable {tableId} items={rows} columns={schema} keyOf={(entry) => entry.id}
        minWidth="32rem" aria-label={t("title")} sort={cloudSearch ? undefined : selectedSort} sortBy={columns.sortBy}
        page={{ page: visiblePage, loading: t("loading"), failed: t("failed"), empty: t("empty"),
            searching: !!search.trim(), noResults: t(entries.next ? "searchMoreHint" : "noResults"),
            retry: retryEntries, feedbackAfter: true, feedback: directoryEmpty ? emptyDirectory : undefined,
            next: entries.next ? { label: t(cloudSearch ? "continueSearch" : "more"), load: entries.more } : undefined }}
        selected={entry => selected.includes(entry.id)} selection={selectMode ? { label: t("selectAll"), render: selectionCell, header: selectionHeader } : undefined}
        actions={{ label: t("actions"), render: rowActions, header: directoryControls, width: "8rem" }}>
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
        <CollectionView page={visiblePage} loading={t("loading")} failed={t("failed")} empty={t("empty")}
            searching={!!search.trim()} noResults={t(entries.next ? "searchMoreHint" : "noResults")} retry={retryEntries}
            feedback={directoryEmpty ? emptyDirectory : undefined}
            next={entries.next ? { label: t(cloudSearch ? "continueSearch" : "more"), load: entries.more } : undefined}>
            {#if layout === "grid"}
                <div class="drive-grid">
                    {#each rows as entry (entry.id)}
                        <article class="drive-tile" class:chosen={selected.includes(entry.id)}>
                            {#if selectMode}{@render selectionCell(entry)}{/if}
                            {#if entry.trashed}
                                <Thumbnail {client} {entry} enabled={false} />
                            {:else}
                                <button type="button" class="drive-tile-preview" use:dragTarget={entry} class:drop-target={dropFolder === entry.id} aria-label={t("open") + " · " + entry.name}
                                    onclick={() => { if (selectMode) selected = toggleSelection(selected, entry.id, batchLimit); else void open(entry); }}>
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
                    <ListItem class="plugin-list-row" selected={selected.includes(entry.id)}>
                        {#snippet leading()}{#if selectMode}{@render selectionCell(entry)}{/if}{/snippet}
                        {@render nameCell(entry)}
                        {#snippet secondary()}
                            <small>{entry.kind === "folder" ? t("folder") : sizeLabel(entry.size, locale)}</small>
                        {/snippet}
                        {#snippet trailing()}{@render rowActions(entry)}{/snippet}
                    </ListItem>
                {/snippet}
            </ListView>
            {/if}
        </CollectionView>
    {/if}
</section>
<FileOperation bind:this={operations} {bridge} {client} {t} confirmTrash={prefs?.confirmTrash} />
{#snippet selectionHeader()}<Checkbox aria-label={t("selectAll")} checked={allSelected} indeterminate={selected.length > 0 && !allSelected} disabled={!rows.length || entries.loading} onchange={togglePage} />{/snippet}
{#snippet selectionCell(entry: Entry)}
    <SelectionCheckbox bind:value={selected} id={entry.id} label={t("selectItem") + " · " + entry.name} limit={batchLimit} />
{/snippet}
{#snippet batchActions(disabled: boolean)}
    <Button variant="ghost" onclick={toggleSelectMode}>{t("done")}</Button>
    {#if canRestore}
        <Button variant="outline" {disabled} onclick={() => batch("restore")}>{t("restoreTrash")}</Button>
    {:else}
        <Button variant="outline" disabled={disabled || !canMutate} onclick={() => batch("move")}>{t("move")}</Button>
        <Button variant="outline" disabled={disabled || !canMutate} onclick={() => batch("copy")}>{t("copy")}</Button>
        <Button variant="outline" disabled={disabled || !canMutate} onclick={() => batch("trash")}>{t("moveToTrash")}</Button>
    {/if}
{/snippet}
{#snippet rowActions(entry: Entry)}<EntityActionMenu label={t("actions") + " · " + entry.name} actions={actions(entry)} />{/snippet}
{#snippet retryEntries()}<Button variant="outline" onclick={entries.retry}>{t("retry")}</Button>{/snippet}

{#snippet nameCell(entry: Entry)}
    {@const Icon = fileIcon(entry)}
    {#snippet target(props: HTMLButtonAttributes)}
        <button {...props} type="button" use:dragTarget={entry} class:drop-target={dropFolder === entry.id} class="ui-focus drive-entity"
            title={entry.name} onclick={() => { if (selectMode || entry.trashed) { selectMode = true; selected = toggleSelection(selected, entry.id, batchLimit); } else void open(entry); }}>
            <EntityLabel name={entry.name}>
                {#snippet icon()}<Icon aria-hidden="true" />{/snippet}
            </EntityLabel>
        </button>
    {/snippet}
    <EntityActionMenu label={t("actions") + " · " + entry.name} actions={actions(entry)} {target}
        onError={cause => { error = errorLabel(cause, t); }} />
{/snippet}
{#snippet emptyDirectory()}
    <EmptyState class="drive-empty" role="status" message={t(search.trim() ? "noResults" : trash ? "emptyTrash" : "emptyFolder")}>
        {#snippet icon()}<FolderIcon aria-hidden="true" />{/snippet}
        {#snippet action()}
            {#if search.trim()}
                <Button size="sm" variant="outline" onclick={resetFilters}>{t("clear")}</Button>
            {:else if writable}
                <Button size="sm" variant="outline" onclick={upload}><UploadIcon aria-hidden="true" />{t("uploadFiles")}</Button>
            {/if}
        {/snippet}
    </EmptyState>
{/snippet}
{#snippet primaryActions()}
    <Button size="sm" onclick={() => operations.show("mkdir", [], resource)}><FolderPlusIcon aria-hidden="true" />{t("newFolder")}</Button>
    <Button size="sm" variant="outline" onclick={upload}><UploadIcon aria-hidden="true" />{t("uploadFiles")}</Button>
{/snippet}
{#snippet directoryControls()}
    <DirectoryToolbar label={t("actions")} filters={directoryFilters} actions={directoryActions} compact />
{/snippet}
{#snippet directoryFilters()}
    <FilterPopover bind:open={filterOpen} bind:ref={filterTrigger} label={t("filters")} count={filters.length}>
        <SearchInput value={search} label={t(cloud && global && writable ? "searchAll" : cloud ? "filterLoaded" : "filterInView")}
            clearLabel={t("clear")} maxlength={192} change={value => { search = value; }} />
        {#if writable}
            <label class="drive-filter-scope"><Checkbox bind:checked={global} />{t("searchAll")}</label>
        {/if}
        {#if filters.length}<Button variant="outline" onclick={resetFilters}>{t("resetFilters")}</Button>{/if}
    </FilterPopover>
{/snippet}
{#snippet directoryActions()}
    <Button size="icon" variant="ghost" aria-pressed={selectMode} aria-label={t(selectMode ? "done" : "select")}
        title={t(selectMode ? "done" : "select")} disabled={!rows.length && !selectMode} onclick={toggleSelectMode}><CheckSquareIcon aria-hidden="true" /></Button>
    <Button size="icon" variant="ghost" aria-label={t("refresh")} title={t("refresh")} disabled={entries.loading}
        onclick={refresh}><RefreshIcon aria-hidden="true" /></Button>
{/snippet}
<style>
    .drive-directory { min-block-size: 100%; }
    .drive-entity { display: inline-flex; align-items: center; max-inline-size: 100%; min-inline-size: 0; min-block-size: var(--milo-control); padding-inline: var(--milo-space-2); border: 0; background: transparent; color: inherit; border-radius: var(--milo-radius-control); cursor: pointer; text-align: start; }
    .drive-entity:hover { background: var(--accent); color: var(--accent-foreground); }
    :global(.drive-empty) { padding: var(--milo-space-6); }
    .drive-directory.drop-target { outline-offset: -2px; }
    .drive-filter-scope { display: flex; align-items: center; gap: var(--milo-space-3); min-block-size: var(--milo-control); }
    .drive-selection { padding: var(--milo-space-3); border-radius: var(--milo-radius-control); background: var(--muted); }
    .drive-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 10rem), 1fr)); gap: var(--milo-space-3); }
    .drive-tile { min-inline-size: 0; display: grid; gap: var(--milo-space-1); padding: var(--milo-space-2);
        border: var(--milo-border-width) solid var(--border); border-radius: var(--milo-radius-control); }
    .drive-tile-preview { display: block; inline-size: 100%; padding: 0; border: 0; background: transparent; color: inherit; cursor: pointer; }
    .drive-tile-preview:focus-visible { outline: 2px solid currentColor; outline-offset: 2px; }
    .drive-tile-info { display: flex; align-items: center; justify-content: space-between; gap: var(--milo-space-1); min-inline-size: 0; }
    .drive-tile-name { min-inline-size: 0; overflow-wrap: anywhere; }
    .drive-tile small { overflow-wrap: anywhere; }
    .drive-tile.chosen { background: var(--selection); color: var(--selection-foreground); }
    .drop-target { outline: 2px solid var(--ring); outline-offset: 2px; }
</style>
