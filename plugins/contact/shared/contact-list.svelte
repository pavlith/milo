<script lang="ts">
    import { untrack } from "svelte";
    import Button from "@milo-platform/extension-ui/ui/button.svelte";
    import DataTable from "@milo-platform/view/data-table.svelte";
    import EmptyState from "@milo-platform/view/empty-state.svelte";
    import FilterBar from "@milo-platform/view/filter-bar.svelte";
    import FilterButton from "@milo-platform/view/filter-button.svelte";
    import GroupedList from "@milo-platform/view/grouped-list.svelte";
    import ListView from "@milo-platform/view/list-view.svelte";
    import ListItem from "@milo-platform/view/list-item.svelte";
    import ValueSelector from "@milo-platform/view/value-selector.svelte";
    import ViewOptions from "@milo-platform/view/view-options.svelte";
    import ViewSelector from "@milo-platform/view/view-selector.svelte";
    import { latestRequest } from "@milo-platform/view/pagination";
    import { paged } from "@milo-platform/view/paged.svelte";
    import ContactPresenter from "./contact-presenter.svelte";
    import ContactMultiSelect from "./contact-multi-select.svelte";
    import ContactSearch from "./contact-search.svelte";
    import ContactsTabs from "./contacts-tabs.svelte";
    import Groups from "./groups.svelte";
    import { viewFor, type BatchOperation, type ContactClient, type Group, type Summary, type View } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, resource = "all", mobile = false }: {
        client: ContactClient; locale: Locale; resource?: string; mobile?: boolean;
    } = $props();
    let t = $derived(translator(locale));
    let section = $state(untrack(() => resource));
    let view = $state<View>(untrack(() => viewFor(resource)));
    let layout = $state<"list" | "table">("list");
    let grouped = $state(false);
    let groups = $state.raw<Group[]>([]);
    let groupError = $state(false);
    let batchGroup = $state("");
    let selectMode = $state(false);
    let selection = $state<string[]>([]);
    let failed = $state(false);
    let busy = $state(false);
    let deletion = $state.raw<Summary[]>();
    let deleteDialog: HTMLDialogElement;
    let menuItem = $state.raw<Summary>();
    let menu: HTMLDialogElement;
    const groupsRequest = latestRequest();
    const list = paged((after) => client.list($state.snapshot(view), after), "", (item: Summary) => item.id);
    let columns = $derived([
        { id: "select", title: t("select"), width: "5rem" }, { id: "name", title: t("name") },
        { id: "email", title: t("email") }, { id: "phone", title: t("phone") },
        { id: "actions", title: t("actions"), width: "7rem" },
    ]);

    $effect(() => {
        void loadGroups();
        return () => groupsRequest.invalidate();
    });

    $effect(() => {
        section;
        view.search; view.kind; view.favorite; view.group; view.sort;
        untrack(() => {
            selection = [];
            list.invalidate(true);
            if (section !== "groups") void list.refresh();
        });
        return () => list.invalidate();
    });
    function switchSection(next: string) {
        section = next;
        view = viewFor(next);
    }
    async function loadGroups() {
        const current = groupsRequest.begin();
        groupError = false;
        try {
            const loaded = await client.groups();
            if (current()) groups = loaded;
        } catch { if (current()) groupError = true; }
    }
    async function launch(operation: () => Promise<void>) {
        failed = false;
        try { await operation(); } catch { failed = true; }
    }
    async function batch(operation: BatchOperation, items: Summary[], group?: string) {
        if (!items.length || busy) return;
        busy = true;
        await launch(async () => {
            await client.batch(operation, items, group);
            selection = [];
            await list.refresh();
        });
        busy = false;
    }
    function askDelete(items: Summary[]) {
        if (!items.length) return;
        deletion = items;
        deleteDialog.showModal();
    }
    function selected() {
        return list.items.filter((item) => selection.includes(item.id));
    }
    function showMenu(item: Summary) {
        menuItem = item;
        menu.showModal();
    }
</script>

<section class={["contact-page contact-stack", mobile && "contact-mobile"]} aria-label={t("contacts")}>
    {#if mobile}<ContactsTabs {t} active={section} change={switchSection} />{/if}
    <div class="contact-row">
        <Button variant="primary" onclick={() => launch(() => client.create("person"))}>{t("create")}</Button>
        <Button onclick={() => launch(() => client.create("organization"))}>{t("createOrg")}</Button>
    </div>
    {#if failed}<p role="alert">{t("actionFailed")}</p>{/if}
    {#if groupError}
        <p role="alert">{t("failed")}</p>
        <Button onclick={loadGroups}>{t("retry")}</Button>
    {/if}
    {#if section === "groups"}
        <Groups {client} {groups} {t} refresh={loadGroups} open={(id) => switchSection("group:" + id)} />
    {:else}
        <FilterBar label={t("filters")}>
            <ContactSearch bind:value={view.search} label={t("search")} clearLabel={t("clear")} />
            <FilterButton label={t("favorites")} active={view.favorite} onclick={() => { view.favorite = !view.favorite; }} />
            <ValueSelector label={t("kind")} value={view.kind} change={(kind) => { view.kind = kind; }}
                options={[{ value: "", label: t("everyone") }, { value: "person", label: t("person") }, { value: "organization", label: t("organization") }]} />
            {#if groups.length}
                <ValueSelector label={t("groups")} value={view.group} change={(group) => { view.group = group; }}
                    options={[{ value: "", label: t("anyGroup") }, ...groups.map((group) => ({ value: group.id, label: group.name }))]} />
            {/if}
        </FilterBar>
        <ViewOptions label={t("options")}>
            {#if !mobile}
                <ViewSelector label={t("view")} value={layout} list={t("list")} table={t("table")} change={(next) => { layout = next; }} />
            {/if}
            <ValueSelector label={t("sort")} value={view.sort} change={(sort) => { view.sort = sort; }}
                options={[{ value: "name", label: t("byName") }, { value: "reverse", label: t("reverse") }, { value: "updated", label: t("updated") }]} />
            {#if layout === "list"}
                <FilterButton label={t("grouped")} active={grouped} onclick={() => { grouped = !grouped; }} />
            {/if}
            <FilterButton label={t("select")} active={selectMode} onclick={() => { selectMode = !selectMode; selection = []; }} />
            <Button variant="ghost" disabled={list.loading} onclick={() => { selection = []; void list.refresh(); }}>{t("reload")}</Button>
        </ViewOptions>
        {#if selectMode}
            <div class="contact-row" role="group" aria-label={t("bulk")}>
                <span role="status">{t("selected")} {selection.length}</span>
                <Button onclick={() => { selection = list.items.slice(0, 24).map((item) => item.id); }}>{t("selectPage")}</Button>
                <Button onclick={() => { selection = []; }}>{t("clear")}</Button>
                <Button disabled={busy || !selection.length} onclick={() => batch("favorite", selected())}>{t("favorite")}</Button>
                <Button disabled={busy || !selection.length} onclick={() => batch("unfavorite", selected())}>{t("unfavorite")}</Button>
                {#if groups.length}
                    <ValueSelector label={t("groups")} value={batchGroup} change={(group) => { batchGroup = group; }}
                        options={[{ value: "", label: t("none") }, ...groups.map((group) => ({ value: group.id, label: group.name }))]} />
                    <Button disabled={busy || !selection.length || !batchGroup} onclick={() => batch("group", selected(), batchGroup)}>{t("assignGroup")}</Button>
                    <Button disabled={busy || !selection.length || !batchGroup} onclick={() => batch("ungroup", selected(), batchGroup)}>{t("removeGroup")}</Button>
                {/if}
                <Button disabled={busy || !selection.length} onclick={() => askDelete(selected())}>{t("delete")}</Button>
            </div>
        {/if}
        {#if list.loading && !list.loaded}<EmptyState role="status" message={t("loading")} />
        {:else if list.failed}<EmptyState role="alert" message={t("failed")} /><Button onclick={() => list.refresh()}>{t("retry")}</Button>
        {:else if list.loaded && !list.items.length}<EmptyState message={t(view.search.trim() ? "noResults" : "empty")} />{/if}
        {#if list.items.length}
            {#if layout === "table" && !mobile}
                <div class="contact-table">
                    <DataTable items={list.items} {columns} keyOf={(item) => item.id} aria-label={t("contacts")}>
                        {#snippet cell(item, column)}
                            {#if column.id === "select"}
                                <ContactMultiSelect item={item} {t} bind:value={selection} />
                            {:else if column.id === "name"}
                                {@render openItem(item)}
                            {:else if column.id === "email"}{item.email}
                            {:else if column.id === "phone"}{item.phone}
                            {:else}<Button variant="ghost" onclick={() => showMenu(item)}>{t("actions")}</Button>{/if}
                        {/snippet}
                    </DataTable>
                </div>
            {:else if grouped}
                <GroupedList items={list.items} group={(item) => item.kind} title={(key) => t(key === "person" ? "persons" : "organizations")}
                    keyOf={(item) => item.id} row={listRow} />
            {:else}
                <ListView items={list.items} keyOf={(item) => item.id} row={listRow} aria-label={t("contacts")} />
            {/if}
        {/if}
        {#if list.next}<Button disabled={list.loading} onclick={list.more}>{t("more")}</Button>{/if}
    {/if}
    <dialog bind:this={deleteDialog} class="contact-sheet" aria-label={t("delete")}>
        <p>{t("confirmDelete")}</p>
        <div class="contact-row">
            <Button onclick={() => { deleteDialog.close(); if (deletion) void batch("delete", deletion); }}>{t("delete")}</Button>
            <Button onclick={() => deleteDialog.close()}>{t("cancel")}</Button>
        </div>
    </dialog>
    <dialog bind:this={menu} class="contact-sheet" aria-label={t("actions")}>
        {#if menuItem}
            {@const item = menuItem}
            <div class="contact-stack">
                <ContactPresenter value={item} />
                <Button onclick={() => { menu.close(); void launch(() => client.open(item.id)); }}>{t("open")}</Button>
                <Button onclick={() => { menu.close(); void batch(item.favorite ? "unfavorite" : "favorite", [item]); }}>{t(item.favorite ? "unfavorite" : "favorite")}</Button>
                <Button onclick={() => { menu.close(); askDelete([item]); }}>{t("delete")}</Button>
                <Button variant="ghost" onclick={() => menu.close()}>{t("cancel")}</Button>
            </div>
        {/if}
    </dialog>
</section>

{#snippet openItem(item: Summary)}
    <button class="contact-open" type="button" onclick={() => launch(() => client.open(item.id))}
        oncontextmenu={mobile ? undefined : (event) => { event.preventDefault(); showMenu(item); }}>
        <ContactPresenter value={item} />
    </button>
{/snippet}
{#snippet listRow(item: Summary)}
    <ListItem class="contact-list-item">
        {#if selectMode}<ContactMultiSelect item={item} {t} bind:value={selection} />{/if}
        {@render openItem(item)}
        {#if item.email}<span class="contact-secondary">{item.email}</span>{/if}
        <Button variant="ghost" aria-label={t("actions") + " " + item.name} onclick={() => showMenu(item)}>{t("actions")}</Button>
    </ListItem>
{/snippet}
