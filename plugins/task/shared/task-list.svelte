<script lang="ts">
    import TaskTreeBranch from "./task-tree-branch.svelte";
    import CompactTask from "./compact-task.svelte";
    import PropertyMenu from "./task-property-menu.svelte";
    import { SelectionToolbar } from "@milo-platform/view/selection-toolbar";
    import { selectPage, reconcileSelection, resolveSelection, singleSelectedResource } from "@milo-platform/view/selection";
    import Plus from "@lucide/svelte/icons/plus";
    import CheckSquareIcon from "@lucide/svelte/icons/square-check";
    import RefreshIcon from "@lucide/svelte/icons/refresh-cw";
    import { Input } from "@milo-platform/ui/input";
    import LabelChips from "./label-chips.svelte";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { onMount, tick, untrack } from "svelte";
    import { Button, buttonVariants } from "@milo-platform/ui/button";
    import * as Popover from "@milo-platform/ui/popover";
    import { SearchInput } from "@milo-platform/ui/search-input";
    import { ListView, ListItem, GroupedList } from "@milo-platform/view/list";
    import { Board, createCollectionDrag, dropPlacement, type DropPlacement } from "@milo-platform/view/board";
    import { FilterChips, FilterPopover, ValueSelector } from "@milo-platform/view/filters";
    import { CollectionView } from "@milo-platform/plugin-ui/view";
    import { DirectoryToolbar } from "@milo-platform/view/layout";
    import { paged } from "@milo-platform/view/pagination";
    import { filters, builtinStatuses, statusResource, statusLabel, priorities, savedViewID, savedViewResource, viewGroups, taskScopes, scopeResource, projectResourceID, localDate, maxTaskSelection, type PatchField, type TaskScope, type ViewConfig, type ViewGroup, type SavedView, type Project, type Label, type StatusDefinition, type Filters, type Status, type Task, type TaskClient } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, resource = "all", mobile = false, onTitle, onDataChanged, onChanged, onSelectEntity }: {
        onDataChanged?: (refresh: () => void) => () => void;
        onChanged?: () => void;
        onSelectEntity?: (id?: string) => void;
        client: TaskClient; locale: Locale; resource?: string; mobile?: boolean; onTitle?: (value: { en: string; ru: string }) => void;
    } = $props();
    let t = $derived(translator(locale));
    const sectionScope = untrack(() => scopeResource(resource));
    const sectionProject = untrack(() => projectResourceID(resource));
    const query = $state<Filters>(untrack(() => ({ ...filters(), status: statusResource(resource), scope: sectionScope, projectId: sectionProject })));
    let layout = $state<"list" | "board">("list");
    let groupBy = $state<ViewGroup>("none");
    const viewID = untrack(() => savedViewID(resource));
    let view = $state<SavedView>();
    let viewReady = $state(!viewID);
    let projectMissing = $state(false);
    let viewError = $state(false);
    let viewLoading = $state(false);
    let viewMissing = $state(false);
    let viewForm = $state(false);
    let viewName = $state("");
    let deleteConfirmation = $state<ConfirmDialog>();
    let surface: HTMLElement;
    let viewWarning = $state(false);
    const viewScope = new AbortController();
    let layoutTouched = false;
    let sortTouched = false;
    const sectionStatus = $derived(statusResource(resource));
    let definitions = $state.raw<StatusDefinition[]>(builtinStatuses);
    let filterOpen = $state(false);
    let filterTrigger = $state<HTMLButtonElement | null>(null);
    let searchInput = $state<HTMLInputElement | null>(null);
    let selectionTrigger = $state<HTMLButtonElement | null>(null);
    let viewOptionsOpen = $state(false);
    let viewOptionsTrigger = $state<HTMLButtonElement | null>(null);
    let labels = $state.raw<Label[]>([]);
    let projects = $state.raw<Project[]>([]);
    const activeFilters = $derived([
        ...(query.scope !== sectionScope ? [{ id: "scope", label: t(query.scope || "allTasks"), clear: () => { query.scope = sectionScope; } }] : []),
        ...(query.status !== sectionStatus ? [{ id: "status", label: query.status ? statusLabel(query.status, definitions, t) : t("all"), clear: () => { query.status = sectionStatus; } }] : []),
        ...(query.priority ? [{ id: "priority", label: t(query.priority), clear: () => { query.priority = ""; } }] : []),
        ...(query.labelId ? [{ id: "label", label: labels.find(item => item.id === query.labelId)?.name ?? t("label"), clear: () => { query.labelId = ""; } }] : []),
        ...(query.projectId && query.projectId !== sectionProject ? [{ id: "project", label: projects.find(item => item.id === query.projectId)?.name ?? t("project"), clear: () => { query.projectId = ""; } }] : []),
    ]);
    const searching = $derived(!!query.search.trim() || activeFilters.length > 0);
    function resetFilters() {
        query.search = ""; query.status = sectionStatus; query.priority = ""; query.project = ""; query.projectId = sectionProject; query.labelId = ""; query.scope = sectionScope;
        if (filterOpen) filterOpen = false;
        else searchInput?.focus();
    }
    function removeFilter(clear: () => void) { clear(); filterTrigger?.focus(); }
    let warning = $state(false);
    let acting = $state(false);
    let moveWarning = $state(false);
    let selected = $state<string[]>([]);
    let selectionMode = $state(false);
    let treeRequested = $state(false);
    let collapsedGroups = $state<string[]>([]);
    let epoch = $state(0);
    let statusCounts = $state.raw<Record<string, number>>();
    let quickOpen = $state(false);
    let quickTitle = $state("");
    let quickStatus = $state("");
    let quickInput = $state<HTMLInputElement | null>(null);
    let quickFailed = $state(false);
    const treeAvailable = $derived(!mobile && layout === "list" && groupBy === "none" &&
        !query.search.trim() && !query.scope && !query.project && !query.projectId && !query.status && !query.priority && !query.labelId && !query.parent);
    const treeMode = $derived(treeRequested && treeAvailable);
    const tasks = paged(async (after, signal) => {
        const input = { ...$state.snapshot(query), rootsOnly: treeMode };
        if (!after && layout === "board" && !mobile) {
            statusCounts = undefined;
            const [page, counts] = await Promise.all([
                client.list(input, after, signal),
                client.statusCounts(input, signal).catch(() => undefined),
            ]);
            if (!signal.aborted) statusCounts = counts;
            return page;
        }
        return client.list(input, after, signal);
    }, "", (task: Task) => task.id);
    let statusOptions = $derived(definitions.map(({ id }) => ({ value: id, label: statusLabel(id, definitions, t) })));
    let scopedStatusOptions = $derived(statusOptions.filter(option => {
        const category = definitions.find(item => item.id === option.value)?.category;
        return query.scope === "completed" ? category === "completed" : !query.scope || (category !== "completed" && category !== "cancelled");
    }));
    const boardColumns = $derived(scopedStatusOptions.filter(({ value }) => !query.status || query.status === value)
        .map(option => ({ ...option, count: statusCounts ? statusCounts[option.value] ?? 0 : undefined })));
    const visibleTasks = $derived(layout === "board"
        ? tasks.items.filter(task => boardColumns.some(column => column.value === task.status))
        : groupBy !== "none" ? tasks.items.filter(task => !collapsedGroups.includes(groupKey(task))) : tasks.items);
    const drag = createCollectionDrag<Task>();
    const quickAvailable = $derived(query.scope !== "upcoming" && query.scope !== "overdue" && !query.search.trim() && (!query.status || scopedStatusOptions.some(item => item.value === query.status)));
    const selectedTasks = $derived(resolveSelection(visibleTasks, selected, task => task.id));
    const inspectedTask = $derived(singleSelectedResource(visibleTasks, selected, task => task.id));
    $effect(() => { if (!mobile) onSelectEntity?.(inspectedTask); });
    onMount(() => () => { if (!mobile) onSelectEntity?.(undefined); });
    const orderFiltered = $derived(!!(query.search.trim() || query.scope || query.project || query.projectId || query.priority || query.labelId || query.parent));
    const manual = $derived(!mobile && !treeMode && (layout === "board" || groupBy === "none") && query.sort === "manual" && !orderFiltered && !acting && !tasks.loading && !tasks.failed && !selectionMode);
    let priorityOptions = $derived(priorities.map((value) => ({ value, label: t(value) })));

    $effect(() => {
        query.search; query.project; query.projectId; query.status; query.priority; query.sort; query.labelId; query.scope; treeMode; layout; groupBy;
        if (!viewReady || viewMissing || projectMissing) return;
        untrack(() => {
            selected = [];
            if (treeMode) selectionMode = false;
            collapsedGroups = [];
            statusCounts = undefined;
            quickOpen = false;
            tasks.invalidate(true);
            void tasks.refresh();
        });
        return () => tasks.invalidate();
    });
    $effect(() => {
        if (tasks.loading || !tasks.loaded || tasks.failed) return;
        const available = new Set(visibleTasks.map(task => task.id));
        untrack(() => {
            const next = reconcileSelection(selected, available);
            if (next.length !== selected.length) selected = next;
        });
    });
    $effect(() => {
        if (viewID) {
            if (view) onTitle?.({ en: view.name, ru: view.name });
            return;
        }
        if (sectionProject) {
            const project = projects.find(item => item.id === sectionProject);
            if (project) onTitle?.({ en: project.name, ru: project.name });
            return;
        }
        if (sectionScope) {
            onTitle?.({ en: translator("en")(sectionScope), ru: translator("ru")(sectionScope) });
            return;
        }
        const label = statusResource(resource);
        onTitle?.({ en: label ? statusLabel(label, definitions, translator("en")) : translator("en")("allTasks"),
            ru: label ? statusLabel(label, definitions, translator("ru")) : translator("ru")("allTasks") });
    });

    let catalogRequest = 0;
    async function refreshCatalogs(signal: AbortSignal) {
        const request = ++catalogRequest;
        try {
            const [names, next, nextLabels] = await Promise.all([client.projectCatalog(signal), client.statusCatalog(signal), client.labelCatalog(signal)]);
            if (signal.aborted || request !== catalogRequest) return;
            projects = names;
            if (sectionProject) projectMissing = !names.some(item => item.id === sectionProject);
            definitions = next;
            labels = nextLabels;
            if (!viewID && query.labelId && !nextLabels.some(item => item.id === query.labelId)) query.labelId = "";
            if (!sectionProject && query.projectId && !names.some(item => item.id === query.projectId) && !viewID) query.projectId = "";
            if (!viewID && query.status && query.status !== sectionStatus && !next.some(item => item.id === query.status)) query.status = sectionStatus;
        } catch { if (!signal.aborted && request === catalogRequest) warning = true; }
    }

    async function loadView() {
        if (!viewID || viewScope.signal.aborted || viewLoading) return;
        viewLoading = true;
        viewError = false;
        viewReady = false;
        viewMissing = false;
        try {
            const saved = await client.getView(viewID, viewScope.signal);
            if (viewScope.signal.aborted) return;
            if (!saved) { viewMissing = true; return; }
            view = saved;
            viewName = saved.name;
            const { layout: nextLayout, groupBy: nextGroup, ...filter } = saved.config;
            Object.assign(query, filters(), filter);
            layout = nextLayout;
            groupBy = nextGroup;
            layoutTouched = true;
            sortTouched = true;
            viewReady = true;
        } catch { if (!viewScope.signal.aborted) viewError = true; }
        finally { if (!viewScope.signal.aborted) viewLoading = false; }
    }

    function config(): ViewConfig {
        return { scope: query.scope, search: query.search, projectId: query.projectId ?? "", status: query.status,
            priority: query.priority, labelId: query.labelId, sort: query.sort, layout, groupBy };
    }

    async function saveCurrent(asNew: boolean) {
        const name = viewName.trim();
        if (acting || !name) return;
        acting = true;
        viewWarning = false;
        try {
            if (asNew || !view) {
                const id = await client.createView(name, config());
                onChanged?.();
                viewForm = false;
                await client.browse(savedViewResource(id));
            } else {
                await client.saveView(view, name, config());
                const updated = await client.getView(view.id, viewScope.signal);
                if (!updated) throw Error("View unavailable");
                view = updated;
                viewName = updated.name;
                viewForm = false;
                onChanged?.();
            }
        } catch { if (!viewScope.signal.aborted) viewWarning = true; }
        finally { if (!viewScope.signal.aborted) acting = false; }
    }

    async function removeView() {
        if (!view || acting) return;
        acting = true;
        try {
            await client.deleteView(view);
            onChanged?.();
            viewMissing = true;
            viewReady = false;
            await client.browse().catch(() => {
                // The missing-view state still offers navigation if the host could not open the list.
            });
        } finally { if (!viewScope.signal.aborted) acting = false; }
    }

    async function confirmRemoveView() {
        viewOptionsOpen = false;
        await tick();
        deleteConfirmation?.show(viewOptionsTrigger ?? undefined);
    }

    function toggleGroup(key: string) {
        collapsedGroups = collapsedGroups.includes(key) ? collapsedGroups.filter(item => item !== key) : [...collapsedGroups, key];
        selected = []; // Never apply a bulk action to a newly hidden row.
    }

    function toggleSelection() {
        selectionMode = !selectionMode;
        if (!selectionMode) selected = [];
    }

    function finishSelection() {
        toggleSelection();
        (visibleTasks.length ? selectionTrigger : searchInput)?.focus();
    }

    function groupKey(task: Task) {
        if (groupBy === "project") return task.projectId || "";
        if (groupBy === "priority") return task.priority;
        return task.status;
    }
    function groupTitle(key: string) {
        if (groupBy === "project") return projects.find(item => item.id === key)?.name ?? (key ? tasks.items.find(item => item.projectId === key)?.project || key : t("noProject"));
        if (groupBy === "priority") return priorityOptions.find(item => item.value === key)?.label ?? key;
        return statusLabel(key, definitions, t);
    }

    // Do not overwrite local filter edits when another surface saves the view.
    // The revision check on Save rejects concurrent edits; Discard reloads them.
    async function checkViewExists(signal: AbortSignal) {
        if (!viewID || !viewReady || viewMissing) return;
        try {
            const saved = await client.getView(viewID, signal);
            if (!signal.aborted && !saved) { viewMissing = true; viewReady = false; }
        } catch { /* preserve the current view on a transient query failure */ }
    }

    onMount(() => {
        const scope = new AbortController();
        if (viewID) void loadView();
        else void client.preferences(scope.signal).then(value => {
            if (!scope.signal.aborted && !layoutTouched) {
                layout = value.layout;
                if (layout === "board" && !mobile && !sortTouched) query.sort = "manual";
            }
        }).catch(() => {});
        void refreshCatalogs(scope.signal);
        const release = onDataChanged?.(() => {
            void refreshCatalogs(scope.signal);
            void checkViewExists(scope.signal);
            if (viewReady && !viewMissing && !projectMissing) { epoch++; void tasks.refresh(); }
        });
        return () => { scope.abort(); viewScope.abort(); release?.(); };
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
    const change = (task: Task, next: Status) => void run(async () => { await client.status(task, next); onChanged?.(); }, true);

    async function patch(items: readonly Task[], field: PatchField, value: string, bulk = false) {
        if (acting || tasks.loading || tasks.failed || !items.length) return;
        if (bulk && (treeMode || items.length !== selected.length || items.some(item => !visibleTasks.some(visible => visible.id === item.id)))) return;
        acting = true;
        warning = false;
        try {
            await client.patch(items, field, value);
            if (bulk) selected = [];
            onChanged?.();
        } catch { warning = true; }
        finally {
            try { epoch++; await tasks.refresh(); }
            finally { acting = false; }
        }
    }

    async function openQuick(status = "") {
        if (acting || !quickAvailable) return;
        quickStatus = status || query.status || (query.scope === "completed" ? "done" : "todo");
        if (!scopedStatusOptions.some(item => item.value === quickStatus)) quickStatus = scopedStatusOptions[0]?.value ?? "todo";
        quickFailed = false;
        quickOpen = true;
        viewForm = false;
        await tick();
        quickInput?.focus();
    }

    async function addQuick() {
        const title = quickTitle.trim();
        if (!title || acting || !quickAvailable || (query.status && query.status !== quickStatus) || !scopedStatusOptions.some(item => item.value === quickStatus)) return;
        const project = projects.find(item => item.id === query.projectId);
        if (query.projectId && !project) { quickFailed = true; return; }
        const due = query.scope === "today" ? localDate() : "";
        acting = true;
        quickFailed = false;
        try {
            await client.quickCreate(title, { projectId: project?.id, status: quickStatus,
                priority: query.priority || "normal", labelIds: query.labelId ? [query.labelId] : [], due });
            quickTitle = "";
            quickOpen = false;
            onChanged?.();
            await tasks.refresh();
        } catch { quickFailed = true; }
        finally { acting = false; }
    }

    async function move(task: Task, status: string, anchor?: Task, placement?: DropPlacement) {
        if (!manual || task.id === anchor?.id) return;
        acting = true;
        moveWarning = false;
        warning = false;
        try {
            await client.move(task, status, placement ?? "end", anchor);
            onChanged?.();
        } catch { moveWarning = true; }
        finally {
            try { await tasks.refresh(); }
            catch { moveWarning = true; }
            finally { acting = false; }
        }
    }

    function neighbor(task: Task, direction: -1 | 1) {
        const items = layout === "board" ? tasks.items.filter(item => item.status === task.status) : tasks.items;
        const at = items.findIndex(item => item.id === task.id);
        return at >= 0 ? items[at + direction] : undefined;
    }
    function step(task: Task, direction: -1 | 1) {
        const anchor = neighbor(task, direction);
        if (anchor) void move(task, layout === "board" ? task.status : "", anchor, direction < 0 ? "before" : "after");
    }
</script>

<section bind:this={surface} tabindex="-1" class={["plugin-page plugin-stack", mobile && "plugin-mobile"]} aria-label={t("title")}>
    {#if projectMissing}
        <ErrorState message={t("projectMissing")}>
            {#snippet retry()}<Button variant="outline" onclick={() => run(() => client.browse())}>{t("allTasks")}</Button>{/snippet}
        </ErrorState>
    {:else if viewMissing}
        <ErrorState message={t("viewMissing")}>
            {#snippet retry()}<Button variant="outline" onclick={() => run(() => client.browse())}>{t("all")}</Button>{/snippet}
        </ErrorState>
    {:else if viewError}
        <ErrorState message={t("viewFailed")}>
            {#snippet retry()}<Button variant="outline" onclick={loadView}>{t("retry")}</Button>{/snippet}
        </ErrorState>
    {:else if !viewReady}
        <LoadingState message={t("loading")} />
    {:else}
    <CollectionView page={tasks} loading={t("loading")} failed={t("failed")} empty={t("empty")} {searching} noResults={t("noResults")}
        emptyAction={!mobile && searching ? resetFilterAction : undefined}
        next={tasks.next ? { label: t("more"), load: tasks.more } : undefined}>
        {#snippet toolbar()}
            {#if mobile}
                <DirectoryToolbar label={t("title")} search={filterInput} primary={mobileCommands} />
                <DirectoryToolbar label={t("filters")} primary={filterFields} view={viewFields} />
            {:else}
                <DirectoryToolbar label={t("actions")} primary={createCommands} search={filterInput}
                    filters={directoryFilters} view={viewOptions} actions={directoryActions} />
                <FilterChips label={t("filters")} filters={activeFilters} removeLabel={label => t("removeFilter") + " · " + label}
                    resetLabel={t("resetFilters")} reset={resetFilters} onRemove={removeFilter} />
            {/if}
            {#if !mobile && !treeMode && selectionMode}
                <SelectionToolbar label={t("selectTasks")} count={selected.length} limit={maxTaskSelection}
                    selectedLabel={count => t("selectedTasks") + ": " + count}
                    selectLabel={t("selectFirst", Math.min(visibleTasks.length, maxTaskSelection))} clearLabel={t("clearSelection")}
                    selectPage={() => { selected = selectPage(visibleTasks, task => task.id, maxTaskSelection); }} clear={() => { selected = []; }}
                    pageAvailable={visibleTasks.length > 0} disabled={tasks.loading || tasks.failed} busy={acting}>
                    {#snippet actions(disabled)}
                        <Button variant="ghost" disabled={acting} onclick={finishSelection}>{t("exitSelection")}</Button>
                        <PropertyMenu label={t("setStatus")} options={statusOptions} {disabled} change={value => { void patch(selectedTasks, "status", value, true); }} />
                        <PropertyMenu label={t("setPriority")} options={priorityOptions} {disabled} change={value => { void patch(selectedTasks, "priority", value, true); }} />
                        <PropertyMenu label={t("setDue")} options={[{ value: localDate(), label: t("today") }, { value: "", label: t("clearDue") }]}
                            {disabled} change={value => { void patch(selectedTasks, "due", value, true); }} />
                    {/snippet}
                </SelectionToolbar>
            {/if}
            {#if !mobile && quickOpen}
                <form class="task-order-actions" onsubmit={event => { event.preventDefault(); void addQuick(); }}>
                    <Input bind:ref={quickInput} type="text" bind:value={quickTitle} placeholder={t("quickTitle")} aria-label={t("quickTitle")}
                        maxlength={220} required disabled={acting} />
                    <ValueSelector label={t("status")} value={quickStatus} options={scopedStatusOptions.filter(item => !query.status || query.status === item.value)}
                        change={value => { quickStatus = value; }} disabled={acting} />
                    <Button type="submit" variant="primary" disabled={acting || !quickTitle.trim()}>{t("new")}</Button>
                    <Button variant="outline" disabled={acting} onclick={() => { quickOpen = false; quickTitle = ""; }}>{t("cancel")}</Button>
                </form>
                {#if quickFailed}<ErrorState message={t("actionFailed")} />{/if}
            {/if}
            {#if !mobile && viewForm}
                <form class="plugin-stack" onsubmit={(event) => { event.preventDefault(); void saveCurrent(!view); }}>
                    <label>{t("viewName")}<Input type="text" bind:value={viewName} maxlength={120} required disabled={acting} /></label>
                    <div class="task-order-actions">
                        <Button type="submit" variant="primary" disabled={acting || !viewName.trim()}>{t("saveView")}</Button>
                        {#if view}<Button variant="outline" disabled={acting || !viewName.trim()} onclick={() => saveCurrent(true)}>{t("saveViewAs")}</Button>{/if}
                        <Button variant="outline" disabled={acting} onclick={() => { viewForm = false; }}>{t("cancel")}</Button>
                    </div>
                </form>
            {/if}
            {#if viewWarning}<ErrorState message={t("viewFailed")} />{/if}
            {#if view}<small>{t("viewHelp")}</small>{/if}
            {#if !mobile && query.sort === "manual" && !treeMode && !selectionMode && (layout === "board" || groupBy === "none")}
                <small>{t(orderFiltered ? "manualFiltered" : "manualHelp")}</small>
            {/if}
            {#if warning}<ErrorState message={t("actionFailed")} />{/if}
            {#if moveWarning}<ErrorState message={t("moveFailed")} />{/if}
        {/snippet}
        {#snippet retry()}<Button variant="outline" onclick={tasks.retry}>{t("retry")}</Button>{/snippet}
        {#if layout === "board" && (tasks.items.length || (!mobile && tasks.loaded && !tasks.failed))}
            <Board columns={boardColumns}
                items={tasks.items} columnOf={(task) => task.status} keyOf={(task) => task.id} card={item} label={t("board")} showCounts={mobile || !!statusCounts} empty={t("empty")}
                emptyForColumn={status => (statusCounts?.[status] ?? 0) > 0 ? t("columnNotLoaded") : !mobile && !statusCounts && tasks.next ? t("columnNotLoaded") : t("empty")}
                dragEnabled={manual} onMove={(task, status, anchor, placement) => { void move(task, status, anchor, placement); }}>
                {#snippet columnActions(status)}
                    {#if !mobile && quickAvailable}
                        <Button variant="ghost" size="icon-xs" aria-label={t("addInColumn") + " · " + statusLabel(status, definitions, t)}
                            title={t("addInColumn")} disabled={acting} onclick={() => openQuick(status)}><Plus aria-hidden="true" /></Button>
                    {/if}
                {/snippet}
            </Board>
        {:else if treeMode && tasks.items.length}
            <ListView items={tasks.items} keyOf={task => task.id} aria-label={t("taskTree")}>
                {#snippet row(task)}<TaskTreeBranch {task} {client} {locale} sort={query.sort} {epoch} row={item} />{/snippet}
            </ListView>
        {:else if tasks.items.length && groupBy !== "none"}
            <GroupedList items={tasks.items} group={groupKey} title={groupTitle} keyOf={(task) => task.id} row={taskRow}
                isExpanded={key => !collapsedGroups.includes(key)} onToggle={toggleGroup} countLabel={count => t("loadedTasks") + ": " + count} />
        {:else if tasks.items.length}
            <ListView items={tasks.items} keyOf={(task) => task.id} aria-label={t("title")} row={taskRow} />
        {/if}
    </CollectionView>
    {/if}
</section>
{#if !mobile}
    <ConfirmDialog bind:this={deleteConfirmation} title={t("deleteView")} description={view && view.name + " · " + t("viewDeleteConfirm")}
        confirmLabel={t("deleteView")} cancelLabel={t("cancel")} errorMessage={t("viewFailed")}
        confirm={removeView} destructive fallback={() => surface} />
{/if}
{#snippet taskRow(task: Task)}
    <ListItem class={mobile ? "plugin-list-row" : "task-list-row"} interactive separator={!mobile} draggable={manual}
        ondragstart={(event) => { if (manual && event.target === event.currentTarget) drag.start(event, task, manual); }}
        ondragend={drag.end}
        ondragover={(event) => drag.over(event, manual)}
        ondrop={(event) => {
            const placement = dropPlacement(event);
            drag.drop(event, manual, (source) => { void move(source, "", task, placement); });
        }}>{@render item(task)}</ListItem>
{/snippet}
{#snippet item(task: Task)}
    {#if mobile}
        <Button class="plugin-grow" variant="ghost" onclick={() => run(() => client.open(task.id))}>{task.title}</Button>
        <small>{[task.project, t(task.priority), task.due ? new Intl.DateTimeFormat(locale, { timeZone: "UTC" }).format(new Date(task.due)) : ""].filter(Boolean).join(" · ")}</small>
        <LabelChips labels={labels.filter(label => task.labelIds.includes(label.id))} />
        <ValueSelector label={t("status")} value={task.status} options={statusOptions} disabled={acting} change={(status) => change(task, status)} />
    {:else}
        <CompactTask {task} {locale} {definitions} {labels} bind:selected disabled={acting || tasks.loading || tasks.failed}
            board={layout === "board"} selectable={selectionMode && !treeMode} open={() => run(() => client.open(task.id))} openParent={() => run(() => client.open(task.parent))}
            createChild={() => run(() => client.create(task.id))}
            patch={(field, value) => { void patch([task], field, value); }}
            canUp={manual && !!neighbor(task, -1)} canDown={manual && !!neighbor(task, 1)} move={direction => step(task, direction)} />
    {/if}
{/snippet}

{#snippet filterInput()}
    <SearchInput bind:ref={searchInput} value={query.search} label={t(mobile ? "search" : "filterInView")} clearLabel={t("clear")} maxlength={192}
        change={(value) => { query.search = value; }} />
{/snippet}
{#snippet createTask()}
    <Button variant="primary" onclick={() => run(() => query.projectId ? client.createInProject(query.projectId) : query.scope === "today" ? client.createToday() : client.create())}>{t("new")}</Button>
{/snippet}
{#snippet mobileCommands()}
    {@render createTask()}
    <Button variant="ghost" disabled={tasks.loading} onclick={() => { epoch++; void tasks.refresh(); }}>{t("refresh")}</Button>
{/snippet}
{#snippet createCommands()}
    {@render createTask()}
    {#if quickAvailable}<Button variant="outline" disabled={acting} onclick={() => openQuick()}>{t("quickCreate")}</Button>{/if}
{/snippet}
{#snippet directoryActions()}
    <Button bind:ref={selectionTrigger} variant="ghost" size="icon" aria-label={t("selectTasks")} title={t("selectTasks")}
        aria-pressed={selectionMode} disabled={treeMode || acting || (!visibleTasks.length && !selectionMode)} onclick={toggleSelection}>
        <CheckSquareIcon aria-hidden="true" />
    </Button>
    <Button variant="ghost" size="icon" aria-label={t("refresh")} title={t("refresh")} disabled={tasks.loading} onclick={() => { epoch++; void tasks.refresh(); }}>
        <RefreshIcon aria-hidden="true" />
    </Button>
{/snippet}

{#snippet filterFields()}
    {#if !mobile && !sectionScope && !sectionStatus}
        <ValueSelector label={t("scope")} value={query.scope} options={[{ value: "" as TaskScope, label: t("allTasks") }, ...taskScopes.map(value => ({ value, label: t(value) }))]}
            change={(value) => { query.scope = value; query.status = sectionStatus; }} />
    {/if}
    <ValueSelector label={t("status")} value={query.status} change={(value) => { query.status = value; }}
        options={[{ value: "", label: t("all") }, ...scopedStatusOptions]} />
    <ValueSelector label={t("priority")} value={query.priority} change={(value) => { query.priority = value; }}
        options={[{ value: "", label: t("all") }, ...priorityOptions]} />
    {#if labels.length}
        <ValueSelector label={t("label")} value={query.labelId} change={(value) => { query.labelId = value; }}
            options={[{ value: "", label: t("all") }, ...labels.map(({ id, name }) => ({ value: id, label: name }))]} />
    {/if}
    {#if projects.length && !sectionProject}
        <ValueSelector label={t("project")} value={query.projectId ?? ""} change={(value) => { query.projectId = value; query.project = ""; }}
            options={[{ value: "", label: t("all") }, ...projects.map(({ id, name }) => ({ value: id, label: name }))]} />
    {/if}
{/snippet}
{#snippet directoryFilters()}
    <FilterPopover bind:open={filterOpen} bind:ref={filterTrigger} label={t("filters")} count={activeFilters.length}>
        {@render filterFields()}
        {#if searching}{@render resetFilterAction()}{/if}
    </FilterPopover>
{/snippet}
{#snippet resetFilterAction()}
    <Button variant="outline" onclick={resetFilters}>{t("resetFilters")}</Button>
{/snippet}
{#snippet viewOptions()}
    <Popover.Root bind:open={viewOptionsOpen}>
        <Popover.Trigger bind:ref={viewOptionsTrigger} class={buttonVariants({ variant: "outline" })}>{t("viewOptions")}</Popover.Trigger>
        <Popover.Content align="end" class="grid gap-2" aria-label={t("viewOptions")}>
            {@render viewFields()}
            <Button variant="outline" disabled={acting} onclick={() => { viewOptionsOpen = false; quickOpen = false; viewName = view?.name ?? ""; viewForm = !viewForm; }}>{t("saveView")}</Button>
            {#if view}
                <Button variant="ghost" disabled={acting || viewLoading} onclick={() => { viewOptionsOpen = false; viewForm = false; viewWarning = false; void loadView(); }}>{t("discard")}</Button>
                <Button variant="ghost" disabled={acting} onclick={confirmRemoveView}>{t("deleteView")}</Button>
            {/if}
        </Popover.Content>
    </Popover.Root>
{/snippet}
{#snippet viewFields()}
    <ValueSelector label={t("view")} value={layout} change={(value) => { layoutTouched = true; layout = value; if (value === "board" && !mobile && !sortTouched) query.sort = "manual"; }}
        options={[{ value: "list", label: t("list") }, { value: "board", label: t("board") }]} />
    {#if treeAvailable}
        <Button variant="outline" aria-pressed={treeMode} disabled={acting} onclick={() => { treeRequested = !treeRequested; }}>{t(treeMode ? "flatList" : "taskTree")}</Button>
    {/if}
    {#if !mobile && layout === "list"}
        <ValueSelector label={t("groupBy")} value={groupBy} options={viewGroups.map(value => ({ value, label: t(value) }))} change={(value) => { groupBy = value; }} />
    {/if}
    <ValueSelector label={t("sort")} value={query.sort} change={(value) => { sortTouched = true; query.sort = value; }}
        options={[{ value: "title", label: t("name") }, { value: "due", label: t("due") }, { value: "priority", label: t("priority") }, ...(!mobile ? [{ value: "manual" as const, label: t("manual") }] : [])]} />
{/snippet}

<style>
    .task-order-actions { display: flex; flex-wrap: wrap; gap: var(--milo-space-1); }
    :global(.task-list-row[draggable="true"]) { cursor: grab; }
</style>
