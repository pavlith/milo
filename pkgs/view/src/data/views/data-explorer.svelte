<script lang="ts">
    import { untrack } from "svelte";
    import type { DataStoreClient, CollectionSchema, DataRecord, QueryResult, ViewCatalog, ViewSpec, Filter, SortField, IndexSpec, ComputedSpec, ComputedValue, ChangeEvent, RecordRelation, JSONValue } from "@milo-platform/data-contract/data";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { Select } from "@milo-platform/ui/select";
    import { Textarea } from "@milo-platform/ui/textarea";
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { DataTable, ColumnManager, createTableColumns, type TableColumn } from "../../collections/table/index";
    import { ListView, ListItem } from "../../collections/list/index";
    import { GridView } from "../../collections/grid/index";
    import { Board } from "../../collections/board/index";
    import { ResourceLink } from "../../resources/index";
    import { resourceURI } from "@milo-platform/data-contract/resource";
    import FieldValue from "../fields/field-value.svelte";
    import FieldEditor from "../fields/field-editor.svelte";
    import { fieldRegistry } from "../fields/registry";
    import RecordForm from "../record/record-form.svelte";
    import ComputedEditor from "../schema/computed-editor.svelte";
    import SchemaDesigner from "../schema/schema-designer.svelte";
    import FilterGroup from "./filter-group.svelte";
    import Transfer from "./transfer.svelte";
    import type { DataExplorerSession } from "../record/session";
    import type { FieldResources } from "../fields/types";
    let { client, collectionId, recordId, invalidation = 0, locale = "en", resources, session = {}, onCatalogChange, ondirty }: {
        recordId?: string; invalidation?: number; session?: DataExplorerSession; client: DataStoreClient; collectionId: string; locale?: "en" | "ru"; resources?: FieldResources; onCatalogChange?: () => void; ondirty?: (dirty: boolean) => void;
    } = $props();
    const labels = $derived(locale === "ru" ? {
        add: "Добавить запись", schema: "Схема", records: "Записи", search: "Полнотекстовый поиск", find: "Найти", sortBy: "Сортировать по", addSort: "Добавить сортировку", ascending: "По возрастанию", descending: "По убыванию", apply: "Применить", reset: "Сбросить", next: "Далее", back: "Назад", refresh: "Обновить", select: "Выбрать", remove: "Удалить", cancel: "Отмена", confirm: "Подтвердить удаление", empty: "Нет записей", properties: "Свойства", activity: "История", relations: "Связи", computed: "Вычисления", saveView: "Сохранить представление", name: "Название", indexes: "Индексы", addIndex: "Добавить индекс", columns: "Колонки", loading: "Загрузка…", failed: "Не удалось выполнить операцию. Обновите данные и повторите попытку.", total: "Всего", page: "Показаны записи текущей страницы", settings: "Настройки", views: "Представления", ungrouped: "Без группы", backlinks: "Обратные ссылки", edit: "Редактировать", chooseDate: "Выберите поле даты", chooseGroup: "Выберите поле группировки", modes: { table: "Таблица", list: "Список", board: "Доска", gallery: "Галерея", calendar: "Календарь" },
    } : {
        add: "Add record", schema: "Schema", records: "Records", search: "Full-text search", find: "Find", sortBy: "Sort by", addSort: "Add sort field", ascending: "Ascending", descending: "Descending", apply: "Apply", reset: "Reset", next: "Next", back: "Back", refresh: "Refresh", select: "Select", remove: "Delete", cancel: "Cancel", confirm: "Confirm deletion", empty: "No records", properties: "Properties", activity: "Activity", relations: "Relations", computed: "Computed", saveView: "Save view", name: "Name", indexes: "Indexes", addIndex: "Add index", columns: "Columns", loading: "Loading…", failed: "Operation failed. Reload the data and try again.", total: "Total", page: "Showing records from the current page", settings: "Settings", views: "Views", ungrouped: "Ungrouped", backlinks: "Backlinks", edit: "Edit", chooseDate: "Choose a date field", chooseGroup: "Choose a grouping field", modes: { table: "Table", list: "List", board: "Board", gallery: "Gallery", calendar: "Calendar" },
    });
    let schema = $state.raw<CollectionSchema>();
    let result = $state.raw<QueryResult>();
    let views = $state.raw<ViewCatalog>();
    let indexes = $state.raw<IndexSpec[]>([]);
    let busy = $state(false), failed = $state(false), writing = $state(false);
    let version = $state(0), after = $state(""), history = $state<string[]>([]);
    let text = $state(""), appliedText = $state(""), filterDraft = $state.raw<Filter>(), filter = $state.raw<Filter>();
    let sort = $state.raw<SortField[]>([]), sortDraft = $state.raw<SortField[]>([]);
    let mode = $state<ViewSpec["kind"]>("table"), viewID = $state("");
    let groupField = $state(""), dateField = $state("");
    let active = $state.raw<DataRecord | undefined>(untrack(() => session.active));
    let creating = $state(untrack(() => !!session.creating)), designing = $state(false), settings = $state(false);
    let selected = $state<string[]>([]), confirming = $state(false);
    let activity = $state.raw<ChangeEvent[]>([]), computed = $state.raw<ComputedValue[]>([]), relations = $state.raw<RecordRelation[]>([]), backlinks = $state.raw<RecordRelation[]>([]);
    let inline = $state<string>(), inlineValue = $state<JSONValue>(null), inlineValid = $state(true);
    let viewName = $state(""), indexKind = $state<IndexSpec["kind"]>("normal"), indexFields = $state<string[]>([]);
    let computedDraft = $state("[]"), computedRevision = $state(0);
    let recordForm = $state<RecordForm>();
    let dirty = $state(untrack(() => !!session.dirty));
    $effect(() => { session.active = active; session.creating = creating; });
    $effect(() => { session.submit = () => recordForm?.save() ?? Promise.resolve(false); session.reset = () => { session.draft = undefined; session.dirty = false; ondirty?.(false); active = undefined; creating = false; return true; }; });
    function dirtyChanged(value: boolean) { dirty = value; session.dirty = value; ondirty?.(value); }
    const columns = createTableColumns("data", () => (schema?.fields ?? []).map(f => ({ id: f.id, title: f.name, sortable: fieldRegistry[f.kind].sortable }) satisfies TableColumn));
    let pendingRecord = untrack(() => session.active || session.creating ? undefined : recordId);
    function refresh() { version++; }
    function resetPage() { after = ""; history = []; selected = []; }
    $effect(() => {
        const api = client, cid = collectionId, cursor = after, queryText = appliedText, queryFilter = filter, order = sort;
        const calendarField = mode === "calendar" ? dateField : "";
        const range = calendarField ? [monthStart, monthEnd] : [];
        version; invalidation;
        const lifetime = new AbortController(); busy = true; failed = false;
        untrack(() => {
            void (async () => {
                try {
                    const metadata = await api.getSchema(cid, lifetime.signal);
                    const [catalog, ix, specs] = await Promise.all([api.listViews(cid, lifetime.signal), api.getIndexes(cid, lifetime.signal), api.listComputed(cid, lifetime.signal)]);
                    // The inspector needs complete rows. Projection belongs to the table.
                    const records = await api.queryRecords({ collectionId: cid, query: {
                        schemaRevision: metadata.collection.revision, after: cursor, limit: 50,
                        count: true, text: queryText || undefined,
                        filter: includeCalendarRange(queryFilter, metadata, calendarField, range), sort: order,
                    } }, lifetime.signal);
                    const previous = active;
                    const target = pendingRecord && !dirty && !creating && !active ? pendingRecord : active?.id;
                    let current = records.items.find(r => r.id === target);
                    if (target && !current && !dirty) {
                        current = await api.getRecord({ collectionId: cid, recordId: target }, lifetime.signal);
                    }
                    lifetime.signal.throwIfAborted();
                    pendingRecord = undefined;
                    if (!dirty && !creating && current && active === previous) {
                        session.draft = undefined;
                        active = current;
                    }
                    if (schema?.collection.revision !== metadata.collection.revision) {
                        if (dirty) { failed = true; return; }
                        schema = metadata;
                    }
                    result = records; views = catalog; indexes = ix.indexes;
                    if (computedRevision !== metadata.collection.revision) {
                        computedDraft = JSON.stringify(specs, null, 2);
                        computedRevision = metadata.collection.revision;
                    }
                    if (viewID && !catalog.views.some(v => v.definition.id === viewID && v.valid)) chooseView("");

                } catch { if (!lifetime.signal.aborted) { failed = true; result = undefined; } }
                finally { if (!lifetime.signal.aborted) busy = false; }
            })();
        });
        return () => lifetime.abort();
    });
    $effect(() => {
        const api = client, cid = collectionId, record = active, revision = schema?.collection.revision; version;
        const lifetime = new AbortController(); activity = []; computed = []; relations = []; backlinks = [];
        if (record && revision) void Promise.all([
            api.listChanges({ collectionId: cid, recordId: record.id, after: 0, limit: 30 }, lifetime.signal),
            api.readComputed({ collectionId: cid, recordId: record.id, revision }, lifetime.signal),
            api.listRecordRelations({ collectionId: cid, recordId: record.id, offset: 0, limit: 100 }, lifetime.signal),
            api.listBacklinks({ target: { owner: "milo.data", type: "record", id: cid + ":" + record.id }, offset: 0, limit: 100 }, lifetime.signal),
        ]).then(([events, values, links, reverse]) => { if (!lifetime.signal.aborted) { activity = events.items; computed = values; relations = links.items; backlinks = reverse.items; } }).catch(() => { if (!lifetime.signal.aborted) failed = true; });
        return () => lifetime.abort();
    });
    async function write(run: () => Promise<unknown>) {
        if (writing) return; writing = true; failed = false;
        try { await run(); refresh(); onCatalogChange?.(); } catch { failed = true; } finally { writing = false; }
    }
    // Temphia table/core/search/_layout.svelte, adapted to Milo's typed filters.
    // MIT notice in pkgs/ui/src/composites/form-field/Temphia-LICENSE.
    function applyFilter() {
        filter = filterDraft;
        appliedText = text;
        sort = sortDraft;
        resetPage();
        refresh();
    }
    async function saveRecord(values: Record<string, JSONValue>) {
        if (!schema) return;
        await client.mutateCollections([{ collectionId, schemaRevision: schema.collection.revision, operations: [{ kind: creating ? "create" : "update", id: creating ? crypto.randomUUID().replaceAll("-", "") : active!.id, revision: creating ? undefined : active!.revision, values }] }]);
        creating = false; active = undefined; session.draft = undefined; dirtyChanged(false); refresh(); onCatalogChange?.();
    }
    async function remove() {
        if (!schema) return;
        await client.mutateCollections([{ collectionId, schemaRevision: schema.collection.revision, operations: selected.map(id => ({ kind: "delete", id, revision: result?.items.find(r => r.id === id)?.revision })) }]);
        if (active && selected.includes(active.id)) { active = undefined; session.draft = undefined; }
        selected = []; confirming = false;
    }
    function chooseView(id: string) {
        const saved = views?.views.find(v => v.valid && v.definition.id === id)?.definition;
        viewID = saved?.id ?? "";
        viewName = saved?.name ?? "";
        mode = saved?.kind ?? "table";
        groupField = saved?.groupField ?? "";
        dateField = saved?.dateField ?? "";
        filter = saved?.query.filter;
        filterDraft = filter;
        appliedText = text = saved?.query.text ?? "";
        sortDraft = sort = saved?.query.sort ?? [];
        columns.showOnly(saved?.query.fields ?? []);
        resetPage();
        refresh();
    }
    async function saveView() {
        if (!schema || !viewName.trim()) return;
        const view: ViewSpec = { id: viewID || crypto.randomUUID().replaceAll("-", ""), name: viewName, kind: mode, query: { filter, text: appliedText || undefined, sort, fields: columns.visible.map(c => c.id), count: true }, groupField: mode === "board" ? groupField : undefined, dateField: mode === "calendar" ? dateField : undefined };
        await client.replaceViews({ collectionId, revision: schema.collection.revision, views: [...(views?.views.map(v => v.definition).filter(v => v.id !== view.id) ?? []), view] }); viewID = view.id;
    }
    const sortableFields = $derived(schema?.fields.filter(field => fieldRegistry[field.kind].sortable) ?? []);
    function changeSort(index: number, entry?: SortField) {
        sortDraft = sortDraft.flatMap((item, position) => position !== index ? [item] : entry ? [entry] : []);
    }
    let group = $derived(schema?.fields.find(f => f.id === groupField));
    let date = $derived(schema?.fields.find(f => f.id === dateField));
    const today = new Date();
    let month = $state(Date.UTC(today.getFullYear(), today.getMonth(), 1));
    const monthStart = $derived(new Date(month));
    const monthEnd = $derived(new Date(Date.UTC(monthStart.getUTCFullYear(), monthStart.getUTCMonth() + 1, 1)));
    const monthLabel = $derived(new Intl.DateTimeFormat(locale, { month: "long", year: "numeric", timeZone: "UTC" }).format(monthStart));
    const firstWeekday = $derived(locale === "ru" ? 1 : 0);
    const leading = $derived((monthStart.getUTCDay() + 7 - firstWeekday) % 7);
    const weekdays = $derived(Array.from({ length: 7 }, (_, index) =>
        new Intl.DateTimeFormat(locale, { weekday: "short", timeZone: "UTC" }).format(Date.UTC(2024, 0, 7 + firstWeekday + index))));
    const days = $derived(Array.from({ length: (monthEnd.getTime() - month) / 86400000 }, (_, index) =>
        new Date(month + index * 86400000).toISOString().slice(0,10)));
    function includeCalendarRange(base: Filter | undefined, metadata: CollectionSchema, id: string, range: Date[]): Filter | undefined {
        const field = metadata.fields.find(item => item.id === id);
        if (!field || !range.length || (field.kind !== "date" && field.kind !== "datetime")) return base;
        const boundary = (day: Date) => field.kind === "date" ? day.toISOString().slice(0, 10) : day.toISOString();
        const bounds: Filter[] = [
            { op: "gte", fieldId: id, value: boundary(range[0]) },
            { op: "lt", fieldId: id, value: boundary(range[1]) },
        ];
        return { op: "and", children: base?.op === "and" ? [...base.children ?? [], ...bounds] : base ? [base, ...bounds] : bounds };
    }
    const recordsByDay = $derived.by(() => {
        const entries = new Map<string, DataRecord[]>();
        for (const record of result?.items ?? []) {
            const value = record.values[dateField];
            if (typeof value !== "string") continue;
            const key = value.slice(0, 10);
            const items = entries.get(key);
            if (items) items.push(record);
            else entries.set(key, [record]);
        }
        return entries;
    });
    function moveMonth(delta: number) {
        month = Date.UTC(monthStart.getUTCFullYear(), monthStart.getUTCMonth() + delta, 1);
        resetPage();
    }
</script>
<div class="explorer">
    <header>
        <h2>{schema?.collection.name ?? collectionId}</h2>
        <Button size="sm" variant="outline" disabled={busy || writing || dirty} onclick={() => { designing = !designing; settings = false; }}>{labels.schema}</Button>
        <Button size="sm" variant="outline" disabled={busy || writing || dirty} onclick={() => { settings = !settings; designing = false; }}>{labels.settings}</Button>
        <Button size="sm" disabled={!schema || busy || writing || dirty || schema.collection.archived} onclick={() => { session.draft = undefined; creating = true; active = undefined; }}>{labels.add}</Button>
        <Button size="sm" variant="ghost" disabled={busy || writing} onclick={refresh}>{labels.refresh}</Button>
    </header>
    {#if busy}<LoadingState message={labels.loading} />{/if}
    {#if failed}<ErrorState message={labels.failed}>{#snippet retry()}<Button size="sm" onclick={refresh}>{labels.refresh}</Button>{/snippet}</ErrorState>{/if}
    {#if schema && designing}
        {#key schema.collection.revision}<SchemaDesigner {schema} {locale} onmigrate={async request => { const result = await client.migrateSchema(request); if (result.applied) { designing = false; refresh(); onCatalogChange?.(); } return result; }} oncancel={() => designing = false} onsave={async fields => { await client.replaceSchema({ collectionId, revision: schema!.collection.revision, groupId: schema!.groupId, fields }); designing = false; refresh(); onCatalogChange?.(); }} />{/key}
    {:else if schema && settings}
        <section>
            {#key schema.collection.id + ":" + schema.collection.revision}
                <Transfer {schema} {client} {locale} rows={result?.items ?? []} disabled={busy || writing} changed={() => { refresh(); onCatalogChange?.(); }}/>
            {/key}
            <h3>{labels.indexes}</h3>
            {#each indexes as index (index.id)}<div class="toolbar"><span>{index.kind}: {index.fields.map(id => schema?.fields.find(f => f.id === id)?.name ?? id).join(", ")}</span><Button variant="ghost" size="xs" disabled={writing} onclick={() => void write(() => client.replaceIndexes({ collectionId, revision: schema!.collection.revision, indexes: indexes.filter(i => i.id !== index.id) }))}>{labels.remove}</Button></div>{/each}
            <div class="toolbar"><Select bind:value={indexKind} aria-label={labels.indexes}><option value="normal">Normal</option><option value="unique">Unique</option><option value="fts">FTS5</option></Select>
                <Select multiple bind:value={indexFields} aria-label={labels.columns}>{#each schema.fields as f}<option value={f.id}>{f.name}</option>{/each}</Select>
                <Button disabled={writing || !indexFields.length} onclick={() => void write(() => client.replaceIndexes({ collectionId, revision: schema!.collection.revision, indexes: [...indexes, { id: crypto.randomUUID().replaceAll("-", ""), kind: indexKind, fields: indexFields }] }))}>{labels.addIndex}</Button>
            </div>
            <h3>{labels.computed}</h3>
            <ComputedEditor {client} {schema} {locale} disabled={writing || busy} append={spec => {
                try {
                    const draft: ComputedSpec[] = JSON.parse(computedDraft);
                    draft.push(spec);
                    computedDraft = JSON.stringify(draft, null, 2);
                    return true;
                } catch { return false; }
            }}/>
            <Textarea aria-label={labels.computed} bind:value={computedDraft} />
            <Button disabled={writing} onclick={() => void write(() => client.replaceComputed({ collectionId, revision: schema!.collection.revision, definitions: JSON.parse(computedDraft) as ComputedSpec[] }))}>{labels.apply}</Button>
            <h3>{labels.views}</h3>
            {#each views?.views ?? [] as view}<div class="toolbar"><span>{view.definition.name}{view.valid ? "" : " ⚠"}</span><Button size="xs" variant="ghost" disabled={writing} onclick={() => void write(() => client.replaceViews({ collectionId, revision: schema!.collection.revision, views: views!.views.filter(v => v.definition.id !== view.definition.id).map(v => v.definition) }))}>{labels.remove}</Button></div>{/each}
        </section>
    {:else if schema}
        <div class="toolbar">
            <Select value={viewID} aria-label={labels.views} onchange={event => chooseView(event.currentTarget.value)}><option value="">—</option>{#each views?.views ?? [] as v}<option value={v.definition.id} disabled={!v.valid}>{v.definition.name}</option>{/each}</Select>
            <Select value={mode} aria-label={labels.views} onchange={event => {
                mode = event.currentTarget.value as ViewSpec["kind"];
                resetPage();
            }}>
                {#each Object.entries(labels.modes) as [kind, title]}<option value={kind}>{title}</option>{/each}
            </Select>
            {#if mode === "board"}<Select bind:value={groupField} aria-label={labels.chooseGroup}><option value="">—</option>{#each schema.fields.filter(f => f.kind === "select") as f}<option value={f.id}>{f.name}</option>{/each}</Select>{/if}
            {#if mode === "calendar"}<Select value={dateField} aria-label={labels.chooseDate} onchange={event => { dateField = event.currentTarget.value; resetPage(); }}><option value="">—</option>{#each schema.fields.filter(f => f.kind === "date" || f.kind === "datetime") as f}<option value={f.id}>{f.name}</option>{/each}</Select>{/if}
            <Input aria-label={labels.name} placeholder={labels.name} bind:value={viewName} />
            <Button size="sm" variant="outline" disabled={writing || !viewName.trim() || (mode === "calendar" && !date) || (mode === "board" && !group)} onclick={() => void write(saveView)}>{labels.saveView}</Button>
        </div>
        <details>
            <summary>{labels.find}</summary>
            <div class="toolbar">
                <Input aria-label={labels.search} placeholder={labels.search} bind:value={text} />
            </div>
            <FilterGroup fields={schema.fields} value={filterDraft} change={next => filterDraft = next} {locale} {resources} />
            {#each sortDraft as order, index (order.fieldId)}
                <div class="toolbar">
                    <Select aria-label={labels.sortBy} value={order.fieldId} onchange={event => changeSort(index, { ...order, fieldId: event.currentTarget.value })}>
                        {#each sortableFields as field (field.id)}
                            <option value={field.id} disabled={sortDraft.some(item => item.fieldId === field.id && item !== order)}>{field.name}</option>
                        {/each}
                    </Select>
                    <Select aria-label={labels.sortBy} value={order.descending ? "descending" : "ascending"}
                        onchange={event => changeSort(index, { ...order, descending: event.currentTarget.value === "descending" })}>
                        <option value="ascending">{labels.ascending}</option>
                        <option value="descending">{labels.descending}</option>
                    </Select>
                    <Button size="xs" variant="ghost" onclick={() => changeSort(index)}>{labels.remove}</Button>
                </div>
            {/each}
            {#if sortDraft.length < 4}
                {@const available = sortableFields.find(field => !sortDraft.some(item => item.fieldId === field.id))}
                <Button size="sm" variant="outline" disabled={!available} onclick={() => {
                    if (available) sortDraft = [...sortDraft, { fieldId: available.id }];
                }}>{labels.addSort}</Button>
            {/if}
            <Button size="sm" disabled={busy} onclick={applyFilter}>{labels.apply}</Button>
            <Button size="sm" variant="ghost" onclick={() => { filterDraft = undefined; sortDraft = []; text = ""; applyFilter(); }}>{labels.reset}</Button>
        </details>
        <details><summary>{labels.columns}</summary><ColumnManager {columns} title={labels.columns} resetLabel={labels.reset} moveLabel={title => title} hint={locale === "ru" ? "Перетащите колонку или используйте стрелки" : "Drag a column or use arrow keys"} /></details>
        <div class="toolbar"><span>{labels.total}: {result?.total ?? "—"}</span>{#if selected.length}<Button size="sm" variant="outline" disabled={writing || dirty || schema.collection.archived} onclick={() => confirming = true}>{labels.remove} ({selected.length})</Button>{/if}</div>
        {#if confirming}<div class="toolbar" role="alert"><Button disabled={writing || dirty} onclick={() => void write(remove)}>{labels.confirm}</Button><Button variant="ghost" disabled={writing} onclick={() => confirming = false}>{labels.cancel}</Button></div>{/if}
        <div class="body" class:inspecting={creating || !!active}>
            <section class="results">
                {#if mode === "table"}
                    <DataTable items={result?.items ?? []} columns={columns.visible} keyOf={r => r.id} sort={sort.length ? { column: sort[0].fieldId, direction: sort[0].descending ? "descending" : "ascending" } : undefined} sortBy={s => { sortDraft = sort = [{ fieldId: s.column, descending: s.direction === "descending" }]; resetPage(); }} selected={r => selected.includes(r.id)} selection={{ label: labels.select, render: selection }} actions={{ label: labels.properties, render: inspect }} aria-label={schema.collection.name}>
                        {#snippet cell(record, column)}
                            {@const field = schema!.fields.find(f => f.id === column.id)!}
                            {#if inline === record.id + ":" + field.id}
                                <FieldEditor {field} value={inlineValue} {locale} {resources} onchange={v => inlineValue = v} onvalidity={v => inlineValid = v} />
                                <Button size="xs" disabled={writing || !inlineValid} onclick={() => void write(async () => { await client.mutateCollections([{ collectionId, schemaRevision: schema!.collection.revision, operations: [{ kind: "update", id: record.id, revision: record.revision, values: { [field.id]: inlineValue } }] }]); inline = undefined; })}>{labels.apply}</Button><Button variant="ghost" size="xs" onclick={() => inline = undefined}>{labels.cancel}</Button>
                            {:else}
                                {@const edit = () => { inline = record.id + ":" + field.id; inlineValue = record.values[field.id] ?? null; }}
                                {#if ["reference", "multireference", "file", "multifile"].includes(field.kind)}
                                    <FieldValue {field} value={record.values[field.id]} {locale} {resources} />
                                    <Button size="xs" variant="ghost" disabled={writing || dirty || schema!.collection.archived} onclick={edit}>{labels.edit}</Button>
                                {:else}
                                    <button class="cell" disabled={writing || dirty || schema!.collection.archived} onclick={edit}>
                                        <FieldValue {field} value={record.values[field.id]} {locale} {resources} />
                                    </button>
                                {/if}
                            {/if}
                        {/snippet}
                    </DataTable>
                {:else if mode === "list"}
                    <ListView items={result?.items ?? []} keyOf={r => r.id}>{#snippet row(record)}<ListItem>{@render card(record)}</ListItem>{/snippet}</ListView>
                {:else if mode === "gallery"}
                    <GridView items={result?.items ?? []} keyOf={r => r.id} tile={card} />
                {:else if mode === "board" && group}
                    <Board columns={[{ value: "", label: labels.ungrouped }, ...(group.options ?? []).map(value => ({ value, label: group?.config?.optionLabels?.[value] ?? value }))]} items={result?.items ?? []} keyOf={r => r.id} columnOf={r => typeof r.values[groupField] === "string" ? r.values[groupField] as string : ""} {card} label={schema.collection.name} dragEnabled={!writing && !dirty && !schema.collection.archived} onMove={(record, value) => void write(() => client.mutateCollections([{ collectionId, schemaRevision: schema!.collection.revision, operations: [{ kind: "update", id: record.id, revision: record.revision, values: { [groupField]: value || null } }] }]))} />
                {:else if mode === "calendar" && date}
                    <div class="toolbar">
                        <Button size="sm" variant="outline" onclick={() => moveMonth(-1)}>{labels.back}</Button>
                        <strong>{monthLabel}</strong>
                        <Button size="sm" variant="outline" onclick={() => moveMonth(1)}>{labels.next}</Button>
                    </div>
                    <div class="calendar">
                        {#each weekdays as name}<small>{name}</small>{/each}
                        {#each days as day, index}
                            <section style:grid-column-start={index === 0 ? leading + 1 : undefined}>
                                <time datetime={day}>{index + 1}</time>
                                {#each (busy ? [] : recordsByDay.get(day) ?? []) as record (record.id)}
                                    <button class="cell" disabled={dirty} onclick={() => { active = record; creating = false; session.draft = undefined; }}>
                                        {String(record.values[schema.fields[0]?.id ?? ""] ?? record.id)}
                                    </button>
                                {/each}
                            </section>
                        {/each}
                    </div>
                {:else if mode === "calendar"}
                    <p>{labels.chooseDate}</p>
                {:else if mode === "board"}
                    <p>{labels.chooseGroup}</p>
                {/if}
                {#if result && !result.items.length}<p>{labels.empty}</p>{/if}
                <div class="toolbar"><Button variant="outline" size="sm" disabled={busy || !history.length} onclick={() => { after = history.pop() ?? ""; selected = []; }}>{labels.back}</Button><Button variant="outline" size="sm" disabled={busy || !result?.next} onclick={() => { history.push(after); after = result!.next!; selected = []; }}>{labels.next}</Button><small>{labels.page}</small></div>
            </section>
            {#if creating || active}
                <aside>
                    <h3>{labels.properties}</h3>
                    {#key creating ? "new" : active?.id + ":" + active?.revision}
                        <RecordForm bind:this={recordForm} patch={!creating} {schema} draft={session.draft} ondraft={values => session.draft = values} initial={creating ? undefined : active?.values} {locale} {resources} disabled={writing || schema.collection.archived} ondirty={dirtyChanged} onsubmit={saveRecord} oncancel={() => { active = undefined; creating = false; session.draft = undefined; dirtyChanged(false); }} />
                    {/key}
                    {#if active}
                        <h4>{labels.computed}</h4>{#each computed as item}<p>{item.definition.name}: {item.valid ? (item.value == null ? "—" : typeof item.value === "object" ? JSON.stringify(item.value) : String(item.value)) : "⚠"}</p>{/each}
                        <h4>{labels.relations}</h4>
                        {#each relations as rel}
                            {@const address = resourceURI(rel.target)}
                            <p>
                                <ResourceLink {address} {locale} {...resources?.link?.(address) ?? { label: address, inline: true }} />
                            </p>
                        {/each}
                        <h4>{labels.backlinks}</h4>
                        {#each backlinks as rel}
                            {@const address = resourceURI({ owner: "milo.data", type: "record", id: rel.collectionId + ":" + rel.recordId })}
                            <p>
                                <ResourceLink {address} {locale} {...resources?.link?.(address) ?? { label: address, inline: true }} />
                            </p>
                        {/each}
                        <h4>{labels.activity}</h4>{#each activity as event}<p><time>{new Date(event.at).toLocaleString(locale)}</time> · {event.kind} · {event.revision}</p>{/each}
                        <small>{active.id} · r{active.revision}</small>
                    {/if}
                </aside>
            {/if}
        </div>
    {/if}
</div>
{#snippet selection(record: DataRecord)}<Checkbox aria-label={labels.select} checked={selected.includes(record.id)} onchange={event => selected = event.currentTarget.checked ? [...selected, record.id] : selected.filter(id => id !== record.id)} />{/snippet}
{#snippet inspect(record: DataRecord)}<Button size="xs" variant="ghost" disabled={dirty} onclick={() => { active = record; creating = false; session.draft = undefined; }}>{labels.properties}</Button>{/snippet}
{#snippet card(record: DataRecord)}
    <div class="card"><Button variant="ghost" disabled={dirty} onclick={() => { active = record; creating = false; session.draft = undefined; }}>{String(record.values[schema?.fields[0]?.id ?? ""] ?? record.id)}</Button>{#each schema?.fields.slice(0, 5) ?? [] as field}<p><small>{field.name}</small> <FieldValue {field} value={record.values[field.id]} {locale} {resources} /></p>{/each}</div>
{/snippet}
<style>
    .explorer { display: grid; align-content: start; gap: var(--milo-space-3); padding: var(--milo-space-4); min-inline-size: 0; block-size: 100%; box-sizing: border-box; overflow: auto; }
    header, .toolbar { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-2); min-inline-size: 0; }
    h2 { margin: 0; flex: 1; font-size: var(--milo-text-title); }
    .toolbar :global(input), .toolbar :global(select) { inline-size: auto; min-inline-size: 6rem; max-inline-size: 18rem; }
    .body { display: grid; min-inline-size: 0; gap: var(--milo-space-4); }
    .body.inspecting { grid-template-columns: minmax(0, 1fr) minmax(16rem, 24rem); }
    .results { min-inline-size: 0; }
    aside { padding: var(--milo-space-3); border-inline-start: 1px solid var(--border); min-inline-size: 0; overflow-wrap: anywhere; }
    .cell { border: 0; background: transparent; color: inherit; text-align: start; cursor: pointer; min-block-size: var(--milo-row); inline-size: 100%; }
    .cell:focus-visible { outline: var(--milo-focus-width) solid var(--ring); }
    .card { padding: var(--milo-space-3); border: 1px solid var(--border); border-radius: var(--radius); overflow-wrap: anywhere; }
    .card p { margin-block: var(--milo-space-2); }
    .calendar { display: grid; grid-template-columns: repeat(7, minmax(5rem, 1fr)); overflow-x: auto; margin-block: .75rem; }
    .calendar section { min-height: 5rem; border: 1px solid var(--border); padding: .35rem; overflow-wrap: anywhere; }
    .calendar .cell { display: block; border-radius: var(--radius); background: var(--muted); margin-top: .25rem; }
    small { color: var(--muted-foreground); }
    @media (max-width: 760px) { .body.inspecting { grid-template-columns: 1fr; } }
</style>
