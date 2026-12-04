<script lang="ts">
    import { onMount, untrack } from "svelte";
    import Button from "@milo-platform/extension-ui/ui/button.svelte";
    import SearchInput from "@milo-platform/extension-ui/ui/search-input.svelte";
    import DataTable from "@milo-platform/view/data-table.svelte";
    import ListView from "@milo-platform/view/list-view.svelte";
    import ListItem from "@milo-platform/view/list-item.svelte";
    import FilterButton from "@milo-platform/view/filter-button.svelte";
    import ObjectSearchBox from "@milo-platform/view/object-search-box.svelte";
    import ViewSelector from "@milo-platform/view/view-selector.svelte";
    import { latestRequest } from "@milo-platform/view/pagination";
    import { paged } from "@milo-platform/view/paged.svelte";
    import { sizeLabel, maxBytes, type DriveClient, type Entry, type PathItem } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, resource, mobile = false, onTitle }: {
        client: DriveClient; locale: Locale; resource: string; mobile?: boolean; onTitle?: (value: { en: string; ru: string }) => void;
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
    let dialog: HTMLDialogElement;
    const pathRequest = latestRequest();
    const entries = paged(async (after) => {
        const current = after ? undefined : pathRequest.begin();
        const result = await client.list({ parent, search, trash, global }, after);
        if (current?.()) path = result.path;
        return result;
    }, "", (entry: Entry) => entry.id);
    let columns = $derived([{ id: "name", title: t("name") }, { id: "size", title: t("size") }, { id: "updated", title: t("updated") }, { id: "actions", title: t("actions") }]);

    const open = (id: string) => void run(() => client.open(id), false);
    $effect(() => {
        parent; trash; search; global;
        untrack(() => { entries.invalidate(true); void entries.refresh(); });
        return () => { entries.invalidate(); pathRequest.invalidate(); };
    });
    $effect(() => {
        if (parent && path.at(-1)?.id !== parent) return;
        const label = Array.from(path.at(-1)?.name ?? "").slice(0, 120).join("");
        onTitle?.(label && parent ? { en: label, ru: label } : trash ? { en: "Trash", ru: "Корзина" } : { en: "My Drive", ru: "Мой диск" });
    });
    onMount(() => () => currentTransfer?.abort());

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
        target = entry; name = entry.name; form = mode; dialog.close();
    }
    const findFolder = async (value: string) => (await client.list({ parent: "", search: value, trash: false, global: true })).items.filter((entry) => entry.kind === "folder");
</script>

<section class={["plugin-page plugin-stack", mobile && "plugin-mobile"]} aria-label={t("title")}>
    <nav class="plugin-row" aria-label={t("title")}>
        <Button variant="ghost" onclick={() => open("root")}>{t("home")}</Button>
        {#if trash}<strong>{t("trash")}</strong>
        {:else}
            {#each path as item (item.id)}
                <Button variant="ghost" aria-current={item.id === parent ? "page" : undefined} onclick={() => open(item.id)}>{item.name}</Button>
            {/each}
            <Button variant="ghost" onclick={() => open("trash")}>{t("trash")}</Button>
        {/if}
    </nav>
    <div class="plugin-row">
        <SearchInput value={search} label={t("search")} clearLabel={t("clear")} maxlength={192} change={(value) => { search = value; }} />
        {#if !trash}<FilterButton label={t("searchAll")} active={global} onclick={() => { global = !global; }} />{/if}
        {#if !mobile}<ViewSelector label={t("view")} value={layout} list={t("list")} table={t("table")} change={(value) => { layout = value; }} />{/if}
        <Button variant="ghost" disabled={entries.loading} onclick={() => entries.refresh()}>{t("refresh")}</Button>
    </div>
    {#if !trash}
        <div class="plugin-row">
            <Button disabled={busy} onclick={() => { name = ""; form = "folder"; }}>{t("newFolder")}</Button>
            <label class="plugin-inline">{t("upload")}
                <input type="file" multiple disabled={busy} onchange={(event) => {
                    void importFiles(event.currentTarget.files);
                    event.currentTarget.value = "";
                }} />
            </label>
        </div>
    {/if}
    {#if progress !== undefined}
        <div class="plugin-row">
            <progress max={1} value={progress} aria-label={t("transfer")}></progress>
            <Button onclick={() => currentTransfer?.abort()}>{t("cancel")}</Button>
        </div>
    {/if}
    {#if form === "folder" || form === "rename"}
        <form class="plugin-row" onsubmit={(event) => {
            event.preventDefault();
            if (form === "folder") void run(() => client.folder(parent, name));
            else if (target) { const entry = target; void run(() => client.move(entry, entry.parent, name)); }
        }}>
            <label>{t("name")} <input required maxlength={240} bind:value={name} disabled={busy} /></label>
            <Button type="submit" variant="primary" disabled={busy}>{t("save")}</Button>
            <Button disabled={busy} onclick={() => { form = undefined; }}>{t("cancel")}</Button>
        </form>
    {:else if form === "move" && target}
        {@const entry = target}
        <div class="plugin-stack">
            <span>{t("move")} · {entry.name}</span>
            <ObjectSearchBox label={t("chooseFolder")} load={findFolder} keyOf={(item) => item.id}
                empty={t("empty")} failed={t("failed")} select={(folder) => void run(() => client.move(entry, folder.id, entry.name))}>
                {#snippet result(item)}{item.name}{/snippet}
            </ObjectSearchBox>
            <div class="plugin-row">
                <Button disabled={busy} onclick={() => run(() => client.move(entry, "", entry.name))}>{t("useRoot")}</Button>
                <Button disabled={busy} onclick={() => { form = undefined; }}>{t("cancel")}</Button>
            </div>
        </div>
    {/if}
    {#if failed}<p role="alert">{t(failed)}</p>{/if}
    {#if entries.failed}
        <p role="alert">{t("failed")}</p><Button onclick={() => entries.refresh()}>{t("retry")}</Button>
    {:else if entries.loading && !entries.loaded}<p role="status">{t("loading")}</p>
    {:else if !entries.items.length}<p>{t("empty")}</p>{/if}
    {#if entries.items.length}
        {#if layout === "table" && !mobile}
            <div class="plugin-table">
                <DataTable items={entries.items} {columns} keyOf={(entry) => entry.id} aria-label={t("title")}>
                    {#snippet cell(entry, column)}
                        {#if column.id === "name"}{@render entryName(entry)}
                        {:else if column.id === "size"}{entry.kind === "file" ? sizeLabel(entry.size, locale) : ""}
                        {:else if column.id === "updated"}{new Intl.DateTimeFormat(locale).format(entry.updated)}
                        {:else}{@render entryActions(entry)}{/if}
                    {/snippet}
                </DataTable>
            </div>
        {:else}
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
    {/if}
    {#if entries.next}<Button disabled={entries.loading} onclick={entries.more}>{t("more")}</Button>{/if}
    <dialog bind:this={dialog} class="plugin-dialog" aria-label={t("actions")}>
        {#if target}
            {@const entry = target}
            <div class="plugin-stack">
                <strong>{entry.name}</strong>
                {#if trash}
                    <Button onclick={() => { dialog.close(); void run(() => client.trash(entry, true)); }}>{t("restoreTrash")}</Button>
                {:else}
                    <Button onclick={() => edit(entry, "rename")}>{t("rename")}</Button>
                    <Button onclick={() => edit(entry, "move")}>{t("move")}</Button>
                    <Button onclick={() => { dialog.close(); void run(() => client.trash(entry)); }}>{t("moveToTrash")}</Button>
                {/if}
                <Button variant="ghost" onclick={() => dialog.close()}>{t("cancel")}</Button>
            </div>
        {/if}
    </dialog>
</section>
{#snippet entryName(entry: Entry)}
    {#if trash}<span class="plugin-grow">{entry.name} <small>{t(entry.kind)}</small></span>
    {:else}<Button variant="ghost" class="plugin-grow" onclick={() => open(entry.id)}>
        {entry.name} <small>{t(entry.kind)}</small>
    </Button>{/if}
{/snippet}
{#snippet entryActions(entry: Entry)}
    <Button variant="ghost" disabled={busy} aria-label={t("actions") + " " + entry.name}
        onclick={() => { target = entry; dialog.showModal(); }}>{t("actions")}</Button>
{/snippet}
