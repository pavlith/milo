<script lang="ts">
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { ActionMenu, type ActionGroup } from "@milo-platform/ui/action-menu";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { SelectionToolbar } from "@milo-platform/view/selection-toolbar";
    import { clearSelection, resolveSelection, selectedCount, selectPage } from "@milo-platform/view/selection";
    import { onMount, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { DataTable } from "@milo-platform/view/table";
    import { PageStatus } from "@milo-platform/view/page-status";
    import { FilterBar, FilterButton, ValueSelector } from "@milo-platform/view/filters";
    import { GroupedList, ListView, ListItem } from "@milo-platform/view/list";
    import { ViewOptions, ViewSelector } from "@milo-platform/view/layout";
    import { latestRequest, paged } from "@milo-platform/view/pagination";
    import ContactPresenter from "./contact-presenter.svelte";
    import ContactMultiSelect from "./contact-multi-select.svelte";
    import ContactSearch from "./contact-search.svelte";
    import ContactsTabs from "./contacts-tabs.svelte";
    import Groups from "./groups.svelte";
    import { viewFor, type BatchOperation, type ContactClient, type Group, type Summary, type View } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, resource = "all", mobile = false, onGroupTitle, onReturn }: {
        client: ContactClient; locale: Locale; resource?: string; mobile?: boolean; onGroupTitle?: (name: string) => void;
        onReturn?: (refresh: () => void) => () => void;
    } = $props();
    let t = $derived(translator(locale));
    let section = $state(untrack(() => resource));
    let view = $state<View>(untrack(() => viewFor(resource)));
    let layout = $state<"list" | "table">("list");
    let grouped = $state(false);
    let groups = $state.raw<Group[]>([]);
    let sectionGroup = $derived(groups.find((group) => "group:" + group.id === section));
    let groupError = $state(false);
    let batchGroup = $state("");
    let selectMode = $state(false);
    let selection = $state<string[]>([]);
    let failed = $state(false);
    let busy = $state(false);
    let deletion = $state.raw<Summary[]>();
    let deleteDialog: ConfirmDialog;
    let menuItem = $state.raw<Summary>();
    let menu: ActionMenu;
    let surface: HTMLElement;
    const selectionLimit = 24;
    let menuGroups = $derived.by((): ActionGroup[] => {
        const item = menuItem;
        if (!item) return [];
        return [{ id: "contact", actions: [
            { id: "open", label: t("open"), run: () => launch(() => client.open(item.id)) },
            { id: "favorite", label: t(item.favorite ? "unfavorite" : "favorite"), disabled: busy,
                run: () => batch(item.favorite ? "unfavorite" : "favorite", [item]) },
            { id: "delete", label: t("delete"), destructive: true, disabled: busy, run: (origin) => askDelete([item], origin) },
        ] }];
    });
    const groupsRequest = latestRequest();
    const list = paged((after, signal) => client.list($state.snapshot(view), after, signal), "", (item: Summary) => item.id);
    let columns = $derived([
        { id: "name", title: t("name") }, { id: "email", title: t("email") }, { id: "phone", title: t("phone") },
    ]);

    $effect(() => {
        void loadGroups();
        return () => groupsRequest.invalidate();
    });

    $effect(() => {
        if (sectionGroup) onGroupTitle?.(sectionGroup.name);
    });

    onMount(() => onReturn?.(refresh));

    $effect(() => {
        section;
        view.search; view.kind; view.favorite; view.group; view.sort;
        untrack(() => {
            selection = clearSelection();
            list.invalidate(true);
            if (section !== "groups") void list.refresh();
        });
        return () => list.invalidate();
    });
    function switchSection(next: string) {
        section = next;
        view = viewFor(next);
    }
    function openGroup(id: string) {
        const next = "group:" + id;
        if (mobile) switchSection(next);
        else void launch(() => client.browse(next));
    }
    async function loadGroups() {
        const current = groupsRequest.begin();
        groupError = false;
        try {
            const loaded = await client.groups();
            if (current()) groups = loaded;
        } catch { if (current()) groupError = true; }
    }
    function refresh() {
        selection = clearSelection();
        void loadGroups();
        if (section !== "groups") void list.refresh();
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
            selection = clearSelection();
            await list.refresh();
        });
        busy = false;
    }
    function askDelete(items: Summary[], origin?: HTMLElement) {
        if (!items.length || busy) return;
        deletion = items;
        deleteDialog.show(origin);
    }
    async function deleteContacts() {
        if (!deletion || busy) return;
        busy = true;
        failed = false;
        try {
            await client.batch("delete", deletion);
            selection = clearSelection();
            await list.refresh();
        } finally {
            busy = false;
        }
    }
    function selected() {
        return resolveSelection(list.items, selection, (item) => item.id);
    }
    function showMenu(item: Summary, origin: HTMLElement) {
        menuItem = item;
        menu.show(origin);
    }
</script>

<section class={["plugin-page plugin-stack", mobile && "plugin-mobile"]} aria-label={t("contacts")} tabindex="-1" bind:this={surface}>
    {#if mobile}
        <ContactsTabs {t} active={section} change={switchSection} mobile />
        {#if sectionGroup}<h2>{sectionGroup.name}</h2>{/if}
    {/if}
    <Toolbar aria-label={t("actions")}>
        <Button variant="primary" onclick={() => launch(() => client.create("person"))}>{t("create")}</Button>
        <Button variant="outline" onclick={() => launch(() => client.create("organization"))}>{t("createOrg")}</Button>
    </Toolbar>
    {#if failed}<ErrorState message={t("actionFailed")} />{/if}
    {#if groupError}
        <ErrorState message={t("failed")}>
            {#snippet retry()}<Button variant="outline" onclick={loadGroups}>{t("retry")}</Button>{/snippet}
        </ErrorState>
    {/if}
    {#if section === "groups"}
        <Groups {client} {groups} {t} {mobile} refresh={loadGroups} open={openGroup} />
    {:else}
        <FilterBar label={t("filters")}>
            {#snippet search()}<ContactSearch bind:value={view.search} label={t("search")} clearLabel={t("clearSearch")} />{/snippet}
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
            <FilterButton label={t("select")} active={selectMode} onclick={() => { selectMode = !selectMode; selection = clearSelection(); }} />
            <Button variant="ghost" disabled={list.loading} onclick={refresh}>{t("reload")}</Button>
        </ViewOptions>
        {#if selectMode}
            <SelectionToolbar label={t("bulk")} count={selectedCount(selection)} limit={selectionLimit}
                selectedLabel={(count) => t("selected") + " " + count} selectLabel={t("selectPage")} clearLabel={t("clear")}
                pageAvailable={!!list.items.length} {busy}
                selectPage={() => { selection = selectPage(list.items, (item) => item.id, selectionLimit); }}
                clear={() => { selection = clearSelection(); }}>
                {#snippet actions(disabled)}
                    <Button variant="outline" {disabled} onclick={() => batch("favorite", selected())}>{t("favorite")}</Button>
                    <Button variant="outline" {disabled} onclick={() => batch("unfavorite", selected())}>{t("unfavorite")}</Button>
                    {#if groups.length}
                        <ValueSelector label={t("groups")} value={batchGroup} {disabled} change={(group) => { batchGroup = group; }}
                            options={[{ value: "", label: t("none") }, ...groups.map((group) => ({ value: group.id, label: group.name }))]} />
                        <Button variant="outline" disabled={disabled || !batchGroup} onclick={() => batch("group", selected(), batchGroup)}>{t("assignGroup")}</Button>
                        <Button variant="outline" disabled={disabled || !batchGroup} onclick={() => batch("ungroup", selected(), batchGroup)}>{t("removeGroup")}</Button>
                    {/if}
                    <Button variant="outline" {disabled} onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => askDelete(selected(), event.currentTarget)}>{t("delete")}</Button>
                {/snippet}
            </SelectionToolbar>
        {/if}
        <PageStatus page={list} loading={t("loading")} failed={t("failed")} empty={t("empty")}
            searching={!!view.search.trim()} noResults={t("noResults")}>
            {#snippet retry()}<Button variant="outline" onclick={list.retry}>{t("retry")}</Button>{/snippet}
        </PageStatus>
        {#if list.items.length}
            {#if layout === "table" && !mobile}
                <DataTable items={list.items} {columns} keyOf={(item) => item.id} minWidth="30rem" aria-label={t("contacts")}
                    selected={(item) => selection.includes(item.id)}
                    selection={selectMode ? { label: t("select"), render: selectItem } : undefined}
                    actions={{ label: t("actions"), render: itemActions }}>
                    {#snippet cell(item, column)}
                        {#if column.id === "name"}{@render openItem(item)}
                        {:else if column.id === "email"}{item.email}
                        {:else if column.id === "phone"}{item.phone}{/if}
                    {/snippet}
                </DataTable>
            {:else if grouped}
                <GroupedList items={list.items} group={(item) => item.kind} title={(key) => t(key === "person" ? "persons" : "organizations")}
                    keyOf={(item) => item.id} row={listRow} />
            {:else}
                <ListView items={list.items} keyOf={(item) => item.id} row={listRow} aria-label={t("contacts")} />
            {/if}
        {/if}
        {#if list.next}<Button variant="outline" disabled={list.loading} onclick={list.more}>{t("more")}</Button>{/if}
    {/if}
    <ConfirmDialog bind:this={deleteDialog} title={t("delete")} description={t("confirmDelete")}
        confirmLabel={t("delete")} cancelLabel={t("cancel")} errorMessage={t("actionFailed")}
        confirm={deleteContacts} destructive sheet={mobile} fallback={() => surface} />
    <ActionMenu bind:this={menu} label={t("actions")} context={menuItem?.name} closeLabel={t("cancel")}
        groups={menuGroups} sheet={mobile} fallback={() => surface} onError={() => { failed = true; }} />
</section>

{#snippet openItem(item: Summary)}
    <button class="contact-open" type="button" onclick={() => launch(() => client.open(item.id))}
        oncontextmenu={mobile ? undefined : (event) => { event.preventDefault(); showMenu(item, event.currentTarget); }}>
        <ContactPresenter value={item} />
    </button>
{/snippet}
{#snippet selectItem(item: Summary)}
    <ContactMultiSelect {item} {t} limit={selectionLimit} disabled={busy} bind:value={selection} />
{/snippet}
{#snippet itemActions(item: Summary)}
    <Button variant="ghost" aria-label={t("actions") + " " + item.name} aria-haspopup="dialog"
        onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => showMenu(item, event.currentTarget)}>{t("actions")}</Button>
{/snippet}
{#snippet listRow(item: Summary)}
    <ListItem selected={selection.includes(item.id)} separator>
        {#snippet leading()}{#if selectMode}{@render selectItem(item)}{/if}{/snippet}
        {@render openItem(item)}
        {#snippet secondary()}{#if item.email}<span class="contact-secondary">{item.email}</span>{/if}{/snippet}
        {#snippet trailing()}{@render itemActions(item)}{/snippet}
    </ListItem>
{/snippet}
