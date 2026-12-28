<script lang="ts">
    import { CollectionView } from "@milo-platform/plugin-ui/view";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { ActionMenu, EntityActionMenu, type ActionGroup, type LocalAction } from "@milo-platform/ui/action-menu";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState, Skeleton } from "@milo-platform/ui/loading-state";
    import { SelectionToolbar } from "@milo-platform/view/selection-toolbar";
    import { clearSelection, reconcileSelection, resolveSelection, selectedCount, selectPage, singleSelectedResource, toggleSelection as toggleSelectedKey } from "@milo-platform/view/selection";
    import { onMount, tick, untrack } from "svelte";
    import type { HTMLButtonAttributes } from "svelte/elements";
    import { Button, buttonVariants } from "@milo-platform/ui/button";
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { SearchInput } from "@milo-platform/ui/search-input";
    import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@milo-platform/ui/dropdown-menu";
    import * as Popover from "@milo-platform/ui/popover";
    import { Segmented } from "@milo-platform/ui/segmented";
    import { createTableColumns, DataTable, TableText, type ColumnStorage, type TableColumn, type TableSort } from "@milo-platform/view/table";
    import { FilterChips, FilterPopover, ValueSelector } from "@milo-platform/view/filters";
    import { DirectoryToolbar } from "@milo-platform/view/layout";
    import { GroupedList, ListView, ListItem } from "@milo-platform/view/list";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { loadColumns } from "@milo-platform/view/column-storage";
    import { paged } from "@milo-platform/view/pagination";
    import ContactRoundIcon from "@lucide/svelte/icons/contact-round";
    import BuildingIcon from "@lucide/svelte/icons/building-2";
    import CheckSquareIcon from "@lucide/svelte/icons/square-check";
    import PencilIcon from "@lucide/svelte/icons/pencil";
    import RefreshIcon from "@lucide/svelte/icons/refresh-cw";
    import EllipsisIcon from "@lucide/svelte/icons/ellipsis";
    import PlusIcon from "@lucide/svelte/icons/plus";
    import SettingsIcon from "@lucide/svelte/icons/sliders-horizontal";
    import StarIcon from "@lucide/svelte/icons/star";
    import TrashIcon from "@lucide/svelte/icons/trash-2";
    import ContactPicker from "./contact-picker.svelte";
    import ContactPresenter from "./contact-presenter.svelte";
    import ContactMultiSelect from "./contact-multi-select.svelte";
    import ContactsTabs from "./contacts-tabs.svelte";
    import Groups from "./groups.svelte";
    import { directoryState, type PresentationState } from "./navigation-state";
    import { viewFor, type BatchOperation, type ContactClient, type Group, type Summary, type View } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, resource = "all", mobile = false, onGroupTitle, active, onGroupRemoved, onContactsRemoved, onDataChanged, presentation, columnStorage, onSelectEntity }: {
        onSelectEntity?: (id?: string) => void;
        client: ContactClient; locale: Locale; resource?: string; mobile?: boolean; onGroupTitle?: (name: string) => void;
        active?: boolean;
        onGroupRemoved?: (id: string) => Promise<boolean>;
        onContactsRemoved?: (ids: string[]) => Promise<void>;
        onDataChanged?: (refresh: () => void) => () => void; presentation?: PresentationState; columnStorage?: ColumnStorage;
    } = $props();
    const restored = untrack(() => directoryState(resource, mobile, presentation?.initial));
    function tableKey(section: string) { return "contacts." + (section === "persons" ? "people" : section); }
    let t = $derived(translator(locale));
    let section = $state(restored.section);
    let view = $state<View>(untrack(() => {
        if (mobile || presentation?.initial) return restored.view;
        const order = loadColumns(columnStorage, tableKey(restored.section))?.sort;
        return { ...restored.view, sort: order?.column === "updated" ? "updated" : order?.direction === "descending" ? "reverse" : "name" };
    }));
    let layout = $state<"list" | "table">(restored.layout);
    let grouped = $state(restored.grouped);
    let position = $state(restored.scroll);
    let restoring = $state(restored.scroll > 0 || restored.pages > 1);
    let scroller: Element | null;
    let firstQuery = true;
    let groupsLoaded = $state(false);
    let groups = $state.raw<Group[]>([]);
    let sectionGroup = $derived(groups.find((group) => "group:" + group.id === section));
    let scope = $derived(viewFor(section));
    let missingGroup = $derived(groupsLoaded && !!scope.group && !sectionGroup);
    let organizationName = $state("");
    let organizationOpen = $state(false);
    let organizationVersion = $state(0);
    let canGroup = $derived(groups.length > 0 && !scope.group);
    let desktopTable = $derived(!mobile && layout === "table" && section !== "groups" && !missingGroup);
    let filters = $derived([
        ...(!scope.kind && view.kind ? [{ id: "kind", label: t(view.kind), clear: () => { view.kind = ""; } }] : []),
        ...(!scope.favorite && view.favorite ? [{ id: "favorite", label: t("favorites"), clear: () => { view.favorite = false; } }] : []),
        ...(view.organization ? [{ id: "organization", label: organizationName || t("organization"),
            clear: () => { view.organization = undefined; } }] : []),
        ...(!scope.group && view.group ? [{ id: "group", label: groups.find(({ id }) => id === view.group)?.name ?? t("groups"),
            clear: () => { view.group = ""; } }] : []),
    ]);
    let groupError = $state(false);
    let batchGroup = $state("");
    let selectMode = $state(false);
    let selection = $state<string[]>([]);
    let inspected = $state<string>();
    let failed = $state(false);
    let busy = $state(false);
    let deletion = $state.raw<Summary[]>();
    let deleteDialog: ConfirmDialog;
    let menuItem = $state.raw<Summary>();
    let menu: ActionMenu;
    let surface: HTMLElement;
    const selectionLimit = 24;
    let selectionTrigger = $state<HTMLButtonElement | null>(null);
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
    function desktopActions(item: Summary): LocalAction[] {
        return [
            { id: "open", label: t("open"), glyph: ContactRoundIcon, run: () => openDetails(item) },
            { id: "edit", label: t("edit"), glyph: PencilIcon, disabled: busy, run: () => { inspected = item.id; return launch(() => client.edit(item.kind, item.id)); } },
            { id: "favorite", label: t(item.favorite ? "unfavorite" : "favorite"), glyph: StarIcon, disabled: busy, run: () => toggleFavorite(item) },
            { id: "delete", label: t("delete"), glyph: TrashIcon, disabled: busy, destructive: true, run: (origin) => askDelete([item], origin) },
        ];
    }
    let groupsRequest: AbortController | undefined;
    const list = paged((after, signal) => client.list($state.snapshot(view), after, signal), "", (item: Summary) => item.id);
    let searching = $derived(!!view.search.trim() || filters.length > 0);
    let empty = $derived(list.loaded && !list.loading && !list.failed && !list.items.length);
    let searchInput = $state<HTMLInputElement | null>(null);
    let optionsOpen = $state(false);
    let filtersOpen = $state(false);
    let filterTrigger = $state<HTMLButtonElement | null>(null);
    let optionsTrigger = $state<HTMLButtonElement | null>(null);
    let tableSort = $derived<TableSort | undefined>(view.sort === "updated" ? undefined
        : { column: "name", direction: view.sort === "reverse" ? "descending" : "ascending" });
    const tableId = $derived(tableKey(section));
    const schema = $derived<TableColumn[]>([
        { id: "name", title: t(scope.kind === "organization" ? "orgName" : "name"), cellClass: "contact-table-name",
            sortable: true, hideable: false },
        { id: "email", title: t("email"), cellClass: "contact-email" },
        { id: "phone", title: t("phone"), cellClass: "contact-phone" },
        ...(scope.kind === "organization" ? [] : [
            { id: "organization", title: t("organization"), cellClass: "contact-work", defaultVisible: false },
            { id: "jobTitle", title: t("jobTitle"), cellClass: "contact-work", defaultVisible: false },
        ]),
    ]);
    const columns = $derived(createTableColumns(tableId, () => schema, columnStorage));

    function setSort(sort: View["sort"]) {
        view.sort = sort;
        if (!mobile) columns.sortBy({ column: sort === "updated" ? "updated" : "name", direction: sort === "name" ? "ascending" : "descending" });
    }

    function cellText(item: Summary, id: string) {
        return id === "email" || id === "phone" || id === "organization" || id === "jobTitle" ? item[id] : "";
    }

    $effect(() => {
        void loadGroups();
        return () => groupsRequest?.abort();
    });

    $effect(() => {
        if (sectionGroup) onGroupTitle?.(sectionGroup.name);
    });
    const inspectedContact = $derived(selectMode ? singleSelectedResource(list.items, selection, item => item.id) : inspected);
    $effect(() => { if (!mobile) onSelectEntity?.(inspectedContact); });

    $effect(() => {
        organizationVersion;
        const id = view.organization;
        if (!id) {
            organizationName = "";
            return;
        }
        const request = new AbortController();
        void client.get(id, request.signal).then((organization) => {
            if (request.signal.aborted) return;
            if (organization?.kind === "organization") organizationName = organization.name;
            else view.organization = undefined;
        }).catch(() => {
            if (!request.signal.aborted) organizationName = "";
        });
        return () => request.abort();
    });

    onMount(() => {
        scroller = mobile ? surface.closest(".mobile-screen") : document.scrollingElement;
        const scrollTarget = mobile ? scroller : document;
        function scroll() {
            if (!restoring) position = scroller?.scrollTop ?? 0;
        }
        scrollTarget?.addEventListener("scroll", scroll, { passive: true });
        const unsubscribe = onDataChanged?.(refresh);
        return () => { scrollTarget?.removeEventListener("scroll", scroll); unsubscribe?.(); if (!mobile) onSelectEntity?.(undefined); };
    });

    let wasActive: boolean | undefined;
    $effect(() => {
        const returning = wasActive === false && active === true;
        wasActive = active;
        if (returning) untrack(refresh);
    });

    $effect(() => {
        if (!restoring || !(section === "groups" ? groupsLoaded : list.loaded)) return;
        void tick().then(() => {
            if (!restoring) return;
            if (scroller) {
                scroller.scrollTop = position;
                position = scroller.scrollTop;
            }
            restoring = false;
        });
    });

    $effect(() => {
        if (restoring) return;
        // The current page count is updated together with the loaded rows.
        list.items;
        presentation?.save(JSON.stringify({
            section, ...$state.snapshot(view), layout, grouped, scroll: position, pages: list.count,
        }));
    });

    $effect(() => {
        section;
        view.search; view.kind; view.favorite; view.group; view.sort; view.organization;
        untrack(() => {
            selection = clearSelection();
            inspected = undefined;
            const pages = firstQuery ? restored.pages : 1;
            if (!firstQuery) {
                restoring = false;
                position = 0;
                if (scroller) scroller.scrollTop = 0;
            }
            firstQuery = false;
            list.invalidate(true);
            if (section !== "groups") void list.refresh(pages);
        });
        return () => list.invalidate();
    });
    function switchSection(next: string) {
        if (section === next) return;
        section = next;
        view = viewFor(next);
        selectMode = false;
    }
    function resetFilters() {
        view = { ...viewFor(section), sort: view.sort };
        if (mobile || !filtersOpen) searchInput?.focus();
    }
    function clearFilter(clear: () => void) {
        clear();
        if (!mobile) filterTrigger?.focus();
    }
    async function changeLayout(next: "list" | "table") {
        if (next === layout) return;
        optionsOpen = false;
        layout = next;
        await tick();
        optionsTrigger?.focus();
    }
    function openGroup(id: string) {
        const next = "group:" + id;
        if (mobile) switchSection(next);
        else void launch(() => client.browse(next));
    }
    async function loadGroups() {
        groupsRequest?.abort();
        const request = new AbortController();
        groupsRequest = request;
        groupError = false;
        try {
            const loaded = await client.groups(request.signal);
            if (!request.signal.aborted) {
                groups = loaded;
                groupsLoaded = true;
                if (view.group && !scope.group && !loaded.some(({ id }) => id === view.group)) view.group = "";
                if (batchGroup && !loaded.some(({ id }) => id === batchGroup)) batchGroup = "";
            }
        } catch { if (!request.signal.aborted) groupError = true; }
    }
    async function refreshList() {
        await list.refresh();
        if (list.loading || list.failed) return;
        const available = new Set(list.items.map(({ id }) => id));
        selection = reconcileSelection(selection, available);
        if (inspected && !available.has(inspected)) inspected = undefined;
    }
    function refresh() {
        void loadGroups();
        organizationVersion++;
        if (section !== "groups") void refreshList();
    }
    function toggleSelection() {
        selectMode = !selectMode;
        selection = clearSelection();
        inspected = undefined;
    }
    function finishSelection() {
        toggleSelection();
        if (!mobile) (list.items.length ? selectionTrigger : searchInput)?.focus();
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
            await refreshList();
        });
        busy = false;
    }
    function openDetails(item: Summary) {
        inspected = item.id;
        return launch(() => client.open(item.id));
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
            const removed = deletion.map(({ id }) => id);
            await client.batch("delete", deletion);
            selection = clearSelection();
            await onContactsRemoved?.(removed);
            await refreshList();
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
    function toggleFavorite(item: Summary) {
        return batch(item.favorite ? "unfavorite" : "favorite", [item]);
    }
</script>

<section class={["plugin-page contact-directory", mobile && "plugin-mobile", desktopTable && "contact-directory-table"]} aria-label={t("contacts")} tabindex="-1" bind:this={surface}>
    {#if mobile}
        <Toolbar aria-label={t("contacts")} class="contact-toolbar contact-toolbar-mobile">
            <ContactsTabs {t} active={section} change={switchSection} groupName={sectionGroup?.name} mobile />
            {#if section !== "groups" && !missingGroup}
                <div class="contact-directory-actions">
                    {@render directoryFilters()}
                    {@render directoryOptions()}
                    {@render newContact()}
                </div>
                <div class="contact-search">{@render searchControl()}</div>
            {/if}
        </Toolbar>
    {:else if section !== "groups" && !missingGroup}
        <DirectoryToolbar label={t("actions")} class="contact-toolbar" primary={newContact} search={searchControl}
            filters={directoryFilters} view={directoryOptions} actions={directoryActions}
            columns={desktopTable ? { columns, title: t("columns"), resetLabel: t("resetColumns"),
                moveLabel: (title) => t("moveColumn", title), hint: t("moveColumnHint") } : undefined} />
    {/if}
    {#if failed}<ErrorState class="contact-directory-feedback" message={t("actionFailed")} />{/if}
    {#if groupError}
        <ErrorState class="contact-directory-feedback" message={t("groupsFailed")}>
            {#snippet retry()}<Button variant="outline" onclick={loadGroups}>{t("retry")}</Button>{/snippet}
        </ErrorState>
    {/if}
    {#if section === "groups"}
        {#if groupsLoaded}
            <Groups {client} {groups} {t} {mobile} refresh={loadGroups} {onGroupRemoved} open={openGroup} />
        {:else if !groupError}
            <LoadingState message={t("loading")} />
        {/if}
    {:else if missingGroup}
        <EmptyState class="contact-empty" message={t("groupMissing")}>
            {#snippet action()}
                <Button variant="outline" onclick={() => mobile ? switchSection("groups") : launch(() => client.browse("all"))}>
                    {t(mobile ? "manageGroups" : "all")}
                </Button>
            {/snippet}
        </EmptyState>
    {:else}
        {#if filters.length}
            <FilterChips class="contact-filter-chips" label={t("filters")} {filters}
                removeLabel={label => t("removeFilter", label)} resetLabel={t("resetFilters")} reset={resetFilters} onRemove={clearFilter} />
        {/if}
        {#if selectMode}
            <div class="contact-selection">
                <SelectionToolbar label={t("bulk")} count={selectedCount(selection)} limit={selectionLimit}
                    selectedLabel={(count) => t("selected") + " " + count}
                    selectLabel={mobile ? t("selectPage") : t("selectFirst", Math.min(list.items.length, selectionLimit))}
                    clearLabel={t("clear")}
                    pageAvailable={!!list.items.length} {busy}
                    selectPage={() => { selection = selectPage(list.items, (item) => item.id, selectionLimit); }}
                    clear={() => { selection = clearSelection(); }}>
                    {#snippet actions(disabled)}
                        <Button variant="ghost" disabled={!mobile && busy} onclick={finishSelection}>{t(mobile ? "done" : "exitSelection")}</Button>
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
            </div>
        {/if}
        <CollectionView class="contact-status" page={list} loading={t("loading")} failed={t("failed")} empty={t("empty")}
            {searching} noResults={t("noResults")} feedback={empty ? directoryEmpty : undefined} feedbackAfter={desktopTable}
            skeleton={desktopTable ? directorySkeleton : undefined}
            next={list.next ? { label: t("more"), load: list.more, class: "contact-load-more" } : undefined}>
            {#snippet retry()}<Button variant="outline" onclick={list.retry}>{t("retry")}</Button>{/snippet}
            {#if desktopTable}
                <DataTable {tableId} items={list.items} columns={columns.visible} keyOf={(item) => item.id} minWidth="0" class="contact-table" aria-label={t("contacts")}
                    scroll={false} sticky aria-busy={list.loading}
                    sort={tableSort} sortBy={({ direction }) => setSort(direction === "ascending" ? "name" : "reverse")}
                    selected={(item) => selection.includes(item.id)}
                    selection={selectMode ? { label: t("select"), render: selectItem } : undefined}
                    actions={{ label: t("actions"), render: itemActions, width: "var(--contact-table-actions-width)" }}>
                    {#snippet cell(item, column)}
                        {#if column.id === "name"}{@render openItem(item)}
                        {:else}
                            {@const value = cellText(item, column.id)}
                            <TableText {value} emptyLabel={t("none")} />
                        {/if}
                    {/snippet}
                </DataTable>
            {:else if list.items.length}
                {#if grouped && !view.kind}
                    <GroupedList items={list.items} group={(item) => item.kind} title={(key) => t(key === "person" ? "persons" : "organizations")}
                        keyOf={(item) => item.id} row={listRow} />
                {:else}
                    <ListView items={list.items} keyOf={(item) => item.id} row={listRow} aria-label={t("contacts")} />
                {/if}
            {/if}
        </CollectionView>
    {/if}
    <ConfirmDialog bind:this={deleteDialog} title={t("delete")} description={mobile || !deletion?.length ? t("confirmDelete")
        : deletion.length === 1 ? t("confirmNamedContact", deletion[0].name) : t("confirmContactCount", deletion.length)}
        confirmLabel={t("delete")} cancelLabel={t("cancel")} errorMessage={t("actionFailed")}
        confirm={deleteContacts} destructive sheet={mobile} fallback={() => surface} />
    <ActionMenu bind:this={menu} label={t("actions")} context={menuItem?.name} closeLabel={t("cancel")}
        groups={menuGroups} sheet={mobile} fallback={() => surface} onError={() => { failed = true; }} />
</section>

{#snippet searchControl()}
    <SearchInput bind:ref={searchInput} value={view.search} label={t(mobile ? "filterContacts" : "filterInView")} clearLabel={t("clearSearch")} maxlength={192}
        change={(value) => { view.search = value; }} />
{/snippet}

{#snippet resetFilterAction()}
    <Button variant="outline" onclick={resetFilters}>{t("resetFilters")}</Button>
{/snippet}

{#snippet directoryActions()}
    <Button bind:ref={selectionTrigger} variant="ghost" size="icon" aria-label={t("select")} title={t("select")}
        aria-pressed={selectMode} disabled={busy || (!list.items.length && !selectMode)} onclick={toggleSelection}>
        <CheckSquareIcon aria-hidden="true" />
    </Button>
    <Button variant="ghost" size="icon" aria-label={t("reload")} title={t("reload")} disabled={list.loading} onclick={refresh}>
        <RefreshIcon aria-hidden="true" />
    </Button>
{/snippet}

{#snippet directoryFilters()}
        {#if !scope.kind || !scope.favorite || canGroup || (!mobile && scope.kind !== "organization")}
            <FilterPopover bind:open={filtersOpen} bind:ref={filterTrigger} label={t("filters")} count={filters.length} class="contact-popover">
                    {#if !scope.kind}
                        <ValueSelector label={t("kind")} value={view.kind} change={(kind) => { view.kind = kind; if (kind === "organization") view.organization = undefined; }}
                            options={[{ value: "", label: t("everyone") }, { value: "person", label: t("person") }, { value: "organization", label: t("organization") }]} />
                    {/if}
                    {#if !mobile && view.kind !== "organization"}
                        <Popover.Root bind:open={organizationOpen}>
                            <Popover.Trigger class={buttonVariants({ variant: "outline" })}>
                                <BuildingIcon aria-hidden="true" />{organizationName || t("filterOrganization")}
                            </Popover.Trigger>
                            <Popover.Content align="start" class="contact-popover" aria-label={t("filterOrganization")}>
                                <ContactPicker {client} {t} kind="organization" select={(item) => {
                                    view.organization = item.id;
                                    organizationName = item.name;
                                    organizationOpen = false;
                                }} />
                            </Popover.Content>
                        </Popover.Root>
                    {/if}
                    {#if canGroup}
                        <ValueSelector label={t("groups")} value={view.group} change={(group) => { view.group = group; }}
                            options={[{ value: "", label: t("anyGroup") }, ...groups.map((group) => ({ value: group.id, label: group.name }))]} />
                    {/if}
                    {#if !scope.favorite}
                        <label class="contact-toggle"><Checkbox bind:checked={view.favorite} /> {t("favorites")}</label>
                    {/if}
                    {#if !mobile && searching}<Button variant="outline" onclick={resetFilters}>{t("resetFilters")}</Button>{/if}
            </FilterPopover>
        {/if}
{/snippet}

{#snippet directoryOptions()}
        <Popover.Root bind:open={optionsOpen}>
            <Popover.Trigger bind:ref={optionsTrigger} class={buttonVariants({ variant: "ghost", size: "icon" })} aria-label={t("options")} title={t("options")}>
                <SettingsIcon aria-hidden="true" />
            </Popover.Trigger>
            <Popover.Content align="end" class="contact-popover" aria-label={t("options")}>
                {#if !mobile}
                    <Segmented label={t("view")} value={layout}
                        options={[{ value: "list", label: t("list") }, { value: "table", label: t("table") }]}
                        change={changeLayout} />
                {/if}
                <ValueSelector label={t("sort")} value={view.sort} change={setSort}
                    options={[{ value: "name", label: t("byName") }, { value: "reverse", label: t("reverse") }, { value: "updated", label: t("updated") }]} />
                {#if (mobile || layout === "list") && !view.kind}
                    <label class="contact-toggle"><Checkbox bind:checked={grouped} /> {t("grouped")}</label>
                {/if}
                {#if mobile}
                    <Button variant="ghost" disabled={!list.items.length && !selectMode} aria-pressed={selectMode}
                        onclick={() => { toggleSelection(); optionsOpen = false; }}>
                        <CheckSquareIcon aria-hidden="true" />{t(selectMode ? "done" : "select")}
                    </Button>
                    <Button variant="ghost" disabled={list.loading} onclick={() => { refresh(); optionsOpen = false; }}>{t("reload")}</Button>
                {/if}
            </Popover.Content>
        </Popover.Root>
{/snippet}

{#snippet newContact()}
    {#if scope.kind}
        {@const kind = scope.kind}
        {@const label = t(kind === "organization" ? "createOrg" : "create")}
        <Button variant="primary" size={mobile ? "icon" : "default"} class="contact-create" aria-label={label} title={label}
            onclick={() => launch(() => client.create(kind))}>
            <PlusIcon aria-hidden="true" />{#if !mobile}<span class="contact-create-label">{label}</span>{/if}
        </Button>
    {:else}
        <DropdownMenu>
            <DropdownMenuTrigger class={buttonVariants({ variant: "primary", size: mobile ? "icon" : "default", class: "contact-create" })}
                aria-label={t("newEntry")} title={t("newEntry")}>
                <PlusIcon aria-hidden="true" />{#if !mobile}<span class="contact-create-label">{t("newEntry")}</span>{/if}
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" class="contact-menu">
                <DropdownMenuItem onSelect={() => launch(() => client.create("person"))}>
                    <ContactRoundIcon aria-hidden="true" />{t("create")}
                </DropdownMenuItem>
                <DropdownMenuItem onSelect={() => launch(() => client.create("organization"))}>
                    <BuildingIcon aria-hidden="true" />{t("createOrg")}
                </DropdownMenuItem>
            </DropdownMenuContent>
        </DropdownMenu>
    {/if}
{/snippet}

{#snippet openItem(item: Summary)}
    {#snippet rowButton(props: HTMLButtonAttributes = {})}
        <button {...props} class="ui-focus contact-open" type="button" title={mobile ? undefined : item.name}
            aria-pressed={!mobile && selectMode ? selection.includes(item.id) : undefined}
            onclick={() => {
                if (!mobile && selectMode) {
                    if (!busy) selection = toggleSelectedKey(selection, item.id, selectionLimit);
                } else void openDetails(item);
            }}>
            <ContactPresenter value={item} desktop={!mobile} showDetails={!desktopTable} secondary={mobile ? item.email || item.phone : undefined} />
            {#if desktopTable}
                <span class="contact-compact-details">
                    {#each columns.visible as column (column.id)}
                        {@const value = cellText(item, column.id)}
                        {#if value}<span class={"contact-compact-" + column.id} title={value}>{value}</span>{/if}
                    {/each}
                </span>
            {/if}
        </button>
    {/snippet}
    {#if mobile}
        {@render rowButton()}
    {:else}
        <EntityActionMenu label={t("actions")} actions={desktopActions(item)} target={rowButton} />
    {/if}
{/snippet}
{#snippet selectItem(item: Summary)}
    <ContactMultiSelect {item} {t} limit={selectionLimit} disabled={busy} bind:value={selection} />
{/snippet}
{#snippet itemActions(item: Summary)}
    {@const label = t("actions") + " · " + item.name}
    <div class="contact-row-actions">
        {#if item.favorite}
            <StarIcon class="contact-star" aria-label={t("favorites")} role="img" />
        {/if}
        {#if mobile}
            <Button variant="ghost" size="icon" aria-label={label} aria-haspopup="dialog"
                onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => showMenu(item, event.currentTarget)}>
                <EllipsisIcon aria-hidden="true" />
            </Button>
        {:else}
            <EntityActionMenu {label} actions={desktopActions(item)} />
        {/if}
    </div>
{/snippet}
{#snippet listRow(item: Summary)}
    <ListItem class="contact-directory-row" interactive selected={selection.includes(item.id)}>
        {#snippet leading()}{#if selectMode}{@render selectItem(item)}{/if}{/snippet}
        {@render openItem(item)}
        {#snippet secondary()}{#if !mobile && item.email}<span class="contact-secondary">{item.email}</span>{/if}{/snippet}
        {#snippet trailing()}{@render itemActions(item)}{/snippet}
    </ListItem>
{/snippet}

{#snippet directoryEmpty()}
    <EmptyState class="contact-empty" role="status" message={t(searching ? "noResults" : scope.favorite ? "emptyFavorites" : "empty")}
        action={searching ? resetFilterAction : undefined}>
        {#snippet icon()}<ContactRoundIcon aria-hidden="true" />{/snippet}
    </EmptyState>
{/snippet}
{#snippet directorySkeleton()}<Skeleton />{/snippet}
