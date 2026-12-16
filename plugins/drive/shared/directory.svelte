<script lang="ts">
    import { Progress } from "@milo-platform/ui/progress";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { Breadcrumbs } from "@milo-platform/ui/breadcrumbs";
    import { ActionMenu, type ActionGroup } from "@milo-platform/ui/action-menu";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Input } from "@milo-platform/ui/input";
    import { onMount, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { SearchInput } from "@milo-platform/ui/search-input";
    import { DataTable } from "@milo-platform/view/table";
    import { ListView, ListItem } from "@milo-platform/view/list";
    import { FilterButton } from "@milo-platform/view/filters";
    import { CollectionView } from "@milo-platform/plugin-ui/view";
    import { ObjectSearchBox, ViewSelector } from "@milo-platform/view/layout";
    import { paged } from "@milo-platform/view/pagination";
    import { sizeLabel, maxBytes, type DriveClient, type Entry, type PathItem } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, resource, mobile = false, onTitle, onDataChanged }: {
        client: DriveClient; locale: Locale; resource: string; mobile?: boolean; onTitle?: (value: { en: string; ru: string }) => void;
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
    let menu: ActionMenu;
    let menuTarget = $state.raw<Entry>();
    let surface: HTMLElement;
    let menuGroups = $derived.by((): ActionGroup[] => {
        const entry = menuTarget;
        if (!entry) return [];
        return [{ id: "file", actions: trash ? [
            { id: "restore", label: t("restoreTrash"), disabled: busy, run: () => run(() => client.trash(entry, true)) },
        ] : [
            { id: "rename", label: t("rename"), disabled: busy, run: () => edit(entry, "rename") },
            { id: "move", label: t("move"), disabled: busy, run: () => edit(entry, "move") },
            { id: "trash", label: t("moveToTrash"), disabled: busy, destructive: true, run: () => run(() => client.trash(entry)) },
        ] }];
    });
    const entries = paged(async (after, signal) => {
        const result = await client.list({ parent, search, trash, global }, after, signal);
        if (!after && !signal.aborted) path = result.path;
        return result;
    }, "", (entry: Entry) => entry.id);
    let columns = $derived([{ id: "name", title: t("name") }, { id: "size", title: t("size"), align: "end" as const }, { id: "updated", title: t("updated") }]);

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
    <Toolbar aria-label={t("title")}>
        <Breadcrumbs label={t("title")} collapseAfter={4} collapsedLabel={t("showPath")} items={[
            { id: "root", label: t("home"), current: !trash && !parent, navigate: () => open("root") },
            ...(!trash ? path.map((item) => ({ id: item.id, label: item.name, current: item.id === parent, navigate: () => open(item.id) })) : []),
            ...(trash ? [{ id: "trash", label: t("trash"), current: true }] : []),
        ]} />
        {#if !trash}<Button variant="ghost" onclick={() => open("trash")}>{t("trash")}</Button>{/if}
    </Toolbar>
    {#snippet searchControl()}<SearchInput value={search} label={t("search")} clearLabel={t("clear")} maxlength={192} change={(value) => { search = value; }} />{/snippet}
    <Toolbar aria-label={t("view")} search={searchControl}>
        {#if !trash}<FilterButton label={t("searchAll")} active={global} onclick={() => { global = !global; }} />{/if}
        {#if !mobile}<ViewSelector label={t("view")} value={layout} list={t("list")} table={t("table")} change={(value) => { layout = value; }} />{/if}
        <Button variant="ghost" disabled={entries.loading} onclick={() => entries.refresh()}>{t("refresh")}</Button>
    </Toolbar>
    {#if !trash}
        <Toolbar aria-label={t("actions")} {busy}>
            <Button variant="outline" disabled={busy} onclick={() => { name = ""; form = "folder"; }}>{t("newFolder")}</Button>
            <FormField label={t("upload")} disabled={busy}>
                {#snippet children(control)}<input {...control} type="file" multiple onchange={(event) => {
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
    <CollectionView page={entries} loading={t("loading")} failed={t("failed")} empty={t("empty")} searching={!!search.trim()} noResults={t("noResults")}
        next={entries.next ? { label: t("more"), load: entries.more } : undefined}>
        {#snippet retry()}<Button variant="outline" onclick={entries.retry}>{t("retry")}</Button>{/snippet}
        {#if entries.items.length}
            {#if layout === "table" && !mobile}
                <DataTable items={entries.items} {columns} keyOf={(entry) => entry.id} minWidth="28rem" aria-label={t("title")}
                    actions={{ label: t("actions"), render: entryActions }}>
                    {#snippet cell(entry, column)}
                        {#if column.id === "name"}{@render entryName(entry)}
                        {:else if column.id === "size"}{entry.kind === "file" ? sizeLabel(entry.size, locale) : ""}
                        {:else if column.id === "updated"}{new Intl.DateTimeFormat(locale).format(entry.updated)}{/if}
                    {/snippet}
                </DataTable>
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
    </CollectionView>
    <ActionMenu bind:this={menu} label={t("actions")} context={menuTarget?.name} closeLabel={t("cancel")}
        groups={menuGroups} sheet={mobile} fallback={() => surface} onError={() => { failed = "actionFailed"; }} />
</section>
{#snippet entryName(entry: Entry)}
    {#if trash}<span class="plugin-grow">{entry.name} <small>{t(entry.kind)}</small></span>
    {:else}<Button variant="ghost" class="plugin-grow" onclick={() => open(entry.id)}>
        {entry.name} <small>{t(entry.kind)}</small>
    </Button>{/if}
{/snippet}
{#snippet entryActions(entry: Entry)}
    <Button variant="ghost" disabled={busy} aria-label={t("actions") + " " + entry.name}
        aria-haspopup="dialog" onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => { menuTarget = entry; menu.show(event.currentTarget); }}>{t("actions")}</Button>
{/snippet}
