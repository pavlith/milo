<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { EntityActionMenu } from "@milo-platform/ui/action-menu";
    import FileOperation from "../../shared/file-operation.svelte";
    import { entryActions, errorLabel, resourceKey } from "../../shared/desktop-presentation";
    import { createTableColumns, DataTable, TableText, TableToolbar, type ColumnStorage, type TableColumn } from "@milo-platform/view/table";
    import { DateValue, EntityLabel, EntityLink } from "@milo-platform/view/presentation";
    import { paged } from "@milo-platform/view/pagination";
    import { sizeLabel, type Entry } from "../../shared/client";
    import { desktopClient, cloudRoot, cloudTrash, cloudShared, cloudRecent, type Bridge, type Preferences } from "../../shared/desktop-client";
    import { translator, type Locale } from "../../shared/i18n";
    import FileIcon from "@lucide/svelte/icons/file";
    import FolderIcon from "@lucide/svelte/icons/folder";

    let { bridge, locale, resource, columnStorage }: {
        bridge: Bridge; locale: Locale; resource: string; columnStorage?: ColumnStorage;
    } = $props();
    const client = desktopClient(bridge);
    let t = $derived(translator(locale));
    let sortKey = $state("name");
    let foldersFirst = $state(true);
    let error = $state("");
    let operations: FileOperation;
    let prefs = $state.raw<Preferences>();
    const writable = $derived(resource !== cloudTrash && resource !== cloudShared && resource !== cloudRecent);
    const tableId = "drive.cloud";
    const schema = $derived<TableColumn[]>([
        { id: "name", title: t("name"), sortable: true, hideable: false },
        { id: "size", title: t("size"), sortable: true, align: "end" },
        { id: "type", title: t("type") },
        { id: "created", title: t("created"), sortable: true },
        { id: "updated", title: t("updated"), sortable: true },
    ]);
    const columns = $derived(createTableColumns(tableId, () => schema, columnStorage));
    const selectedSort = $derived(columns.sort);
    const serverSort = $derived(selectedSort ? (selectedSort.direction === "descending" ? "-" : "") + selectedSort.column : sortKey);
    const dateFormat = $derived(new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" }));
    const entries = paged(async (after, signal) =>
        client.list({ resource, after, sort: serverSort, mixed: !foldersFirst }, signal), "", (entry: Entry) => entry.id);
    $effect(() => {
        resource; serverSort; foldersFirst;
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
            if (entry.kind === "folder") await client.open(entry.id);
            else await client.beginTransfer("download", entry.id);
        } catch (cause) { error = errorLabel(cause, t); }
    }
    function actions(entry: Entry) {
        return entryActions(entry, t, op => operations.show(op, [entry]),
            entry.kind === "folder" ? () => void open(entry) : undefined,
            entry.kind === "file" ? () => void open(entry) : undefined);
    }
    async function upload() {
        error = "";
        try { await client.beginTransfer("uploadFiles", resource); }
        catch (cause) { error = errorLabel(cause, t); }
    }
    onMount(() => {
        const scope = new AbortController();
        const loadPrefs = () => void client.preferences(scope.signal).then(value => {
            if (!scope.signal.aborted) prefs = value;
        }).catch(() => {});
        loadPrefs();
        const release = bridge.onDataChanged(() => { void entries.refresh(); loadPrefs(); });
        const refresh = bridge.onRefresh(() => { void entries.refresh(); });
        return () => { scope.abort(); release(); refresh(); };
    });
    function refresh() { void entries.refresh(); }
</script>

<section class="plugin-page plugin-stack" aria-label={t("title")}>
    <TableToolbar label={t("view")} actions={refreshAction}
        columns={{ columns, title: t("columns"), resetLabel: t("resetColumns"),
            moveLabel: (title) => t("moveColumn") + " · " + title, hint: t("moveColumnHint") }} />
    {#if writable}
        <div class="plugin-row">
            <Button variant="outline" onclick={() => operations.show("mkdir", [], resource)}>{t("newFolder")}</Button>
            <Button variant="outline" onclick={upload}>{t("uploadFiles")}</Button>
        </div>
    {/if}
    {#if error}<ErrorState message={error} />{/if}
    <DataTable {tableId} items={entries.items} columns={columns.visible} keyOf={(entry) => entry.id}
        minWidth="32rem" aria-label={t("title")} sort={selectedSort} sortBy={columns.sortBy}
        page={{ page: entries, loading: t("loading"), failed: t("failed"), empty: t("empty"),
            retry: retryEntries, feedbackAfter: true,
            next: entries.next ? { label: t("more"), load: entries.more } : undefined }}
        actions={{ label: t("actions"), render: rowActions }}>
        {#snippet cell(entry, column)}
            {#if column.id === "name"}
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
</section>
<FileOperation bind:this={operations} {bridge} {client} {t} confirmTrash={prefs?.confirmTrash} />
{#snippet rowActions(entry: Entry)}<EntityActionMenu label={t("actions") + " · " + entry.name} actions={actions(entry)} />{/snippet}
{#snippet refreshAction()}<Button variant="ghost" onclick={refresh}>{t("refresh")}</Button>{/snippet}
{#snippet retryEntries()}<Button variant="outline" onclick={entries.retry}>{t("retry")}</Button>{/snippet}
