<script lang="ts">
    import { Progress } from "@milo-platform/ui/progress";
    import { ContentHeader } from "@milo-platform/ui/section";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { Breadcrumbs } from "@milo-platform/ui/breadcrumbs";
    import { ActionMenu, EntityActionMenu, type LocalAction } from "@milo-platform/ui/action-menu";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Input } from "@milo-platform/ui/input";
    import { onMount, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { SearchInput } from "@milo-platform/ui/search-input";
    import { createTableColumns, DataTable, TableText, TableToolbar, type ColumnStorage, type TableColumn } from "@milo-platform/view/table";
    import { DateValue, EntityLabel, EntityLink } from "@milo-platform/view/presentation";
    import FileIcon from "@lucide/svelte/icons/file";
    import FolderIcon from "@lucide/svelte/icons/folder";
    import PencilIcon from "@lucide/svelte/icons/pencil";
    import MoveIcon from "@lucide/svelte/icons/folder-input";
    import TrashIcon from "@lucide/svelte/icons/trash-2";
    import RestoreIcon from "@lucide/svelte/icons/rotate-ccw";
    import type { HTMLButtonAttributes } from "svelte/elements";
    import { ListView, ListItem } from "@milo-platform/view/list";
    import { FilterButton } from "@milo-platform/view/filters";
    import { CollectionView } from "@milo-platform/plugin-ui/view";
    import { ObjectSearchBox, ViewSelector } from "@milo-platform/view/layout";
    import { paged } from "@milo-platform/view/pagination";
    import { sizeLabel, maxBytes, type DriveClient, type Entry, type PathItem } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, resource, mobile = false, onTitle, onDataChanged, columnStorage }: {
        client: DriveClient; locale: Locale; resource: string; mobile?: boolean; onTitle?: (value: { en: string; ru: string }) => void;
        columnStorage?: ColumnStorage;
        onDataChanged?: (refresh: () => void) => () => void;
    } = $props();
    let t = $derived(translator(locale));
    let trash = $derived(resource === "trash");
    let parent = $derived(resource === "root" || trash ? "" : resource);
    let search = $state("");
    let global = $state(false);
    let layout = $state<"list" | "table">("list");
    let path = $state.raw<PathItem[]>([]);
    let form = $state<"folder" | "rename" | "move">();
    let target = $state.raw<Entry>();
    let name = $state("");
    let failed = $state<"actionFailed" | "tooLarge">();
    let busy = $state(false);
    let progress = $state<number>();
    let currentTransfer: AbortController | undefined;
    let menu = $state<ActionMenu>();
    let menuTarget = $state.raw<Entry>();
    let surface: HTMLElement;
    function actionsFor(entry: Entry, icons = true): LocalAction[] {
        return trash ? [
            { id: "restore", label: t("restoreTrash"), glyph: icons ? RestoreIcon : undefined, disabled: busy, run: () => run(() => client.trash(entry, true)) },
        ] : [
            { id: "rename", label: t("rename"), glyph: icons ? PencilIcon : undefined, disabled: busy, run: () => edit(entry, "rename") },
            { id: "move", label: t("move"), glyph: icons ? MoveIcon : undefined, disabled: busy, run: () => edit(entry, "move") },
            { id: "trash", label: t("moveToTrash"), glyph: icons ? TrashIcon : undefined, disabled: busy, destructive: true, run: () => run(() => client.trash(entry)) },
        ];
    }
    const entries = paged(async (after, signal) => {
        const result = await client.list({ parent, search, trash, global }, after, signal);
        if (!after && !signal.aborted) path = result.path;
        return result;
    }, "", (entry: Entry) => entry.id);
    const dateFormat = $derived(new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" }));
    const collator = $derived(new Intl.Collator(locale, { numeric: true }));
    const tableId = $derived("drive." + resource);
    const tableMode = $derived(!mobile && layout === "table");
    const canSort = $derived(entries.loaded && !entries.next);
    const schema = $derived<TableColumn[]>([
        { id: "name", title: t("name"), sortable: canSort, hideable: false },
        { id: "size", title: t("size"), align: "end", sortable: canSort },
        { id: "updated", title: t("updated"), sortable: canSort },
    ]);
    const columns = $derived(createTableColumns(tableId, () => schema, columnStorage));
    const sort = $derived(columns.sort);
    const rows = $derived.by(() => {
        if (!sort || !canSort) return entries.items;
        const { column, direction } = sort;
        const order = direction === "ascending" ? 1 : -1;
        return [...entries.items].sort((a, b) => order * (column === "size" ? a.size - b.size
            : column === "updated" ? a.updated - b.updated : collator.compare(a.name, b.name)));
    });

    const open = (id: string) => void run(() => client.open(id), false);
    $effect(() => {
        parent; trash; search; global;
        untrack(() => { entries.invalidate(true); void entries.refresh(); });
        return () => entries.invalidate();
    });
    $effect(() => {
        if (parent && path.at(-1)?.id !== parent) return;
        const label = Array.from(path.at(-1)?.name ?? "").slice(0, 120).join("");
        onTitle?.(label && parent ? { en: label, ru: label } : trash ? { en: "Trash", ru: "Корзина" } : { en: "My Drive", ru: "Мой диск" });
    });
    onMount(() => () => currentTransfer?.abort());
    onMount(() => onDataChanged?.(() => {
        if (!trash && (!parent || global)) void entries.refresh();
    }));

    async function run(operation: () => Promise<void>, reload = true) {
        if (busy) return;
        busy = true;
        failed = undefined;
        try {
            await operation();
            if (reload) { form = undefined; await entries.refresh(); }
        } catch { failed = "actionFailed"; }
        finally { busy = false; }
    }
    async function importFiles(files: FileList | null) {
        const batch = Array.from(files ?? []);
        if (!batch.length || busy) return;
        if (batch.some((file) => file.size > maxBytes)) { failed = "tooLarge"; return; }
        const scope = new AbortController();
        currentTransfer = scope;
        progress = 0;
        await run(async () => {
            try {
                for (const [index, file] of batch.entries()) {
                    await client.upload(file, parent, undefined, scope.signal, (fraction) => {
                        progress = (index + fraction) / batch.length;
                    });
                }
            } catch (error) {
                if (!scope.signal.aborted) throw error;
            }
        });
        currentTransfer = undefined;
        progress = undefined;
    }
    function edit(entry: Entry, mode: "rename" | "move") {
        target = entry; name = entry.name; form = mode;
    }
    const findFolder = async (value: string, signal: AbortSignal) =>
        (await client.list({ parent: "", search: value, trash: false, global: true }, "", signal)).items.filter((entry) => entry.kind === "folder");
</script>

<section class={["plugin-page plugin-stack", mobile && "plugin-mobile"]} aria-label={t("title")} tabindex="-1" bind:this={surface}>
    {#if mobile}
        <Toolbar aria-label={t("title")}>{@render directoryPath()}</Toolbar>
    {:else}
        <ContentHeader label={t("title")} summary={directoryPath} />
    {/if}
    {#snippet searchControl()}<SearchInput value={search} label={t(mobile ? "search" : "filterInView")} clearLabel={t("clear")} maxlength={192} change={(value) => { search = value; }} />{/snippet}
    {#if mobile}
        <Toolbar aria-label={t("view")} search={searchControl}>
            {@render filterScope()}
            {@render refreshAction()}
        </Toolbar>
    {:else}
        <TableToolbar label={t("view")} filters={searchControl} view={viewControl} actions={refreshAction}
            columns={tableMode ? { columns, title: t("columns"), resetLabel: t("resetColumns"),
                moveLabel: (title) => t("moveColumn") + " · " + title, hint: t("moveColumnHint") } : undefined} />
    {/if}
    {#if !trash}
        <Toolbar aria-label={t("actions")} {busy}>
            <Button variant="outline" disabled={busy} onclick={() => { name = ""; form = "folder"; }}>{t("newFolder")}</Button>
            <FormField label={t("upload")} disabled={busy}>
                {#snippet children(control)}<Input {...control} type="file" multiple onchange={(event) => {
                    void importFiles(event.currentTarget.files);
                    event.currentTarget.value = "";
                }} />{/snippet}
            </FormField>
        </Toolbar>
    {/if}
    {#if progress !== undefined}
        <Toolbar aria-label={t("transfer")}>
            <Progress max={1} value={progress} class="min-w-24 flex-1" aria-label={t("transfer")} />
            <Button variant="outline" onclick={() => currentTransfer?.abort()}>{t("cancel")}</Button>
        </Toolbar>
    {/if}
    {#if form === "folder" || form === "rename"}
        <form class="plugin-row" onsubmit={(event) => {
            event.preventDefault();
            if (form === "folder") void run(() => client.folder(parent, name));
            else if (target) { const entry = target; void run(() => client.move(entry, entry.parent, name)); }
        }}>
            <FormField label={t("name")} required disabled={busy} horizontal>
                {#snippet children(control)}<Input {...control} maxlength={240} bind:value={name} />{/snippet}
            </FormField>
            <Button type="submit" variant="primary" disabled={busy}>{t("save")}</Button>
            <Button variant="outline" disabled={busy} onclick={() => { form = undefined; }}>{t("cancel")}</Button>
        </form>
    {:else if form === "move" && target}
        {@const entry = target}
        <div class="plugin-stack">
            <span>{t("move")} · {entry.name}</span>
            <ObjectSearchBox label={t("chooseFolder")} clearLabel={t("clear")} load={findFolder} keyOf={(item) => item.id}
                empty={t("empty")} loading={t("loading")} failed={t("failed")} retry={t("retry")} select={(folder) => void run(() => client.move(entry, folder.id, entry.name))}>
                {#snippet result(item)}{item.name}{/snippet}
            </ObjectSearchBox>
            <div class="plugin-row">
                <Button variant="outline" disabled={busy} onclick={() => run(() => client.move(entry, "", entry.name))}>{t("useRoot")}</Button>
                <Button variant="outline" disabled={busy} onclick={() => { form = undefined; }}>{t("cancel")}</Button>
            </div>
        </div>
    {/if}
    {#if failed}<ErrorState message={t(failed)} />{/if}
    {#if tableMode}
        <DataTable {tableId} items={rows} columns={columns.visible} keyOf={(entry) => entry.id} minWidth="28rem" aria-label={t("title")}
            sort={canSort ? sort : undefined} sortBy={columns.sortBy}
            page={{ page: entries, loading: t("loading"), failed: t("failed"), empty: t("empty"), searching: !!search.trim(),
                noResults: t("noResults"), retry: retryEntries, feedbackAfter: true,
                next: entries.next ? { label: t("more"), load: entries.more } : undefined }}
            actions={{ label: t("actions"), render: entryActions }}>
            {#snippet cell(entry, column)}
                {#if column.id === "name"}{@render entryName(entry)}
                {:else if column.id === "size"}<TableText value={entry.kind === "file" ? sizeLabel(entry.size, locale) : undefined} />
                {:else if column.id === "updated"}<DateValue value={entry.updated} formatter={dateFormat} />{/if}
            {/snippet}
        </DataTable>
    {:else}
        <CollectionView page={entries} loading={t("loading")} failed={t("failed")} empty={t("empty")} searching={!!search.trim()}
            noResults={t("noResults")} retry={retryEntries} next={entries.next ? { label: t("more"), load: entries.more } : undefined}>
            {#if entries.items.length}
                <ListView items={entries.items} keyOf={(entry) => entry.id}>
                    {#snippet row(entry)}
                        <ListItem class="plugin-list-row">
                            {@render entryName(entry)}
                            {#if entry.kind === "file"}<small>{sizeLabel(entry.size, locale)}</small>{/if}
                            {@render entryActions(entry)}
                        </ListItem>
                    {/snippet}
                </ListView>
            {/if}
        </CollectionView>
    {/if}
    {#if mobile}<ActionMenu bind:this={menu} label={t("actions")} context={menuTarget?.name} closeLabel={t("cancel")}
        groups={menuTarget ? [{ id: "file", actions: actionsFor(menuTarget, false) }] : []} sheet={mobile} fallback={() => surface} onError={() => { failed = "actionFailed"; }} />{/if}
</section>

{#snippet directoryPath()}
    <Breadcrumbs label={t("title")} collapseAfter={4} collapsedLabel={t("showPath")} items={[
        { id: "root", label: t("home"), current: !trash && !parent, navigate: () => open("root") },
        ...(!trash ? path.map((item) => ({ id: item.id, label: item.name, current: item.id === parent, navigate: () => open(item.id) })) : []),
        ...(trash ? [{ id: "trash", label: t("trash"), current: true }] : []),
    ]} />
    {#if !trash}<Button variant="ghost" onclick={() => open("trash")}>{t("trash")}</Button>{/if}
{/snippet}

{#snippet retryEntries()}<Button variant="outline" onclick={entries.retry}>{t("retry")}</Button>{/snippet}
{#snippet filterScope()}
    {#if !trash}<FilterButton label={t("searchAll")} active={global} onclick={() => { global = !global; }} />{/if}
{/snippet}
{#snippet viewControl()}
    <ViewSelector label={t("view")} value={layout} list={t("list")} table={t("table")} change={(value) => { layout = value; }} />
{/snippet}
{#snippet refreshAction()}<Button variant="ghost" disabled={entries.loading} onclick={() => entries.refresh()}>{t("refresh")}</Button>{/snippet}
{#snippet entryName(entry: Entry)}
    {#if mobile}
        {#if trash}<span class="plugin-grow">{entry.name} <small>{t(entry.kind)}</small></span>
        {:else}<Button variant="ghost" class="plugin-grow" onclick={() => open(entry.id)}>
            {entry.name} <small>{t(entry.kind)}</small>
        </Button>{/if}
    {:else if trash}
        {@render entryLabel(entry)}
    {:else}
        {#snippet link(props: HTMLButtonAttributes)}
            <EntityLink {...props} onclick={() => open(entry.id)}>{@render entryLabel(entry)}</EntityLink>
        {/snippet}
        <EntityActionMenu label={t("actions")} actions={actionsFor(entry)} target={link} />
    {/if}
{/snippet}
{#snippet entryLabel(entry: Entry)}
    {@const Icon = entry.kind === "folder" ? FolderIcon : FileIcon}
    <EntityLabel name={entry.name} secondary={tableMode ? undefined : t(entry.kind)}>
        {#snippet icon()}<Icon aria-hidden="true" />{/snippet}
    </EntityLabel>
{/snippet}
{#snippet entryActions(entry: Entry)}
    {#if mobile}
        <Button variant="ghost" disabled={busy} aria-label={t("actions") + " " + entry.name}
            aria-haspopup="dialog" onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => { menuTarget = entry; menu?.show(event.currentTarget); }}>{t("actions")}</Button>
    {:else}
        <EntityActionMenu label={t("actions") + " · " + entry.name} actions={actionsFor(entry)} />
    {/if}
{/snippet}
