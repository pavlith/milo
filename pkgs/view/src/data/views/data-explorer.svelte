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
    import FieldValue from "../fields/field-value.svelte";
    import FieldEditor from "../fields/field-editor.svelte";
    import { fieldRegistry } from "../fields/registry";
    import RecordForm from "../record/record-form.svelte";
    import ComputedEditor from "../schema/computed-editor.svelte";
    import SchemaDesigner from "../schema/schema-designer.svelte";
    import Transfer from "./transfer.svelte";
    import type { DataExplorerSession } from "../record/session";
    import type { FieldResources } from "../fields/types";
    let { client, collectionId, recordId, invalidation = 0, locale = "en", resources, session = {}, onCatalogChange, ondirty }: {
        recordId?: string; invalidation?: number; session?: DataExplorerSession; client: DataStoreClient; collectionId: string; locale?: "en" | "ru"; resources?: FieldResources; onCatalogChange?: () => void; ondirty?: (dirty: boolean) => void;
    } = $props();
    const labels = $derived(locale === "ru" ? {
        add: "Добавить запись", schema: "Схема", records: "Записи", search: "Полнотекстовый поиск", find: "Найти", filter: "Фильтр JSON", apply: "Применить", reset: "Сбросить", next: "Далее", back: "Назад", refresh: "Обновить", select: "Выбрать", remove: "Удалить", cancel: "Отмена", confirm: "Подтвердить удаление", empty: "Нет записей", properties: "Свойства", activity: "История", relations: "Связи", computed: "Вычисления", saveView: "Сохранить представление", name: "Название", indexes: "Индексы", addIndex: "Добавить индекс", columns: "Колонки", loading: "Загрузка…", failed: "Не удалось выполнить операцию. Обновите данные и повторите попытку.", total: "Всего", page: "Показаны записи текущей страницы", settings: "Настройки", views: "Представления", ungrouped: "Без группы",
    } : {
        add: "Add record", schema: "Schema", records: "Records", search: "Full-text search", find: "Find", filter: "JSON filter", apply: "Apply", reset: "Reset", next: "Next", back: "Back", refresh: "Refresh", select: "Select", remove: "Delete", cancel: "Cancel", confirm: "Confirm deletion", empty: "No records", properties: "Properties", activity: "Activity", relations: "Relations", computed: "Computed", saveView: "Save view", name: "Name", indexes: "Indexes", addIndex: "Add index", columns: "Columns", loading: "Loading…", failed: "Operation failed. Reload the data and try again.", total: "Total", page: "Showing records from the current page", settings: "Settings", views: "Views", ungrouped: "Ungrouped",
    });
    let schema = $state.raw<CollectionSchema>();
    let result = $state.raw<QueryResult>();
    let views = $state.raw<ViewCatalog>();
    let indexes = $state.raw<IndexSpec[]>([]);
    let busy = $state(false), failed = $state(false), writing = $state(false);
    let version = $state(0), after = $state(""), history = $state<string[]>([]);
    let text = $state(""), appliedText = $state(""), filterDraft = $state(""), filter = $state.raw<Filter>();
    let sort = $state.raw<SortField[]>([]);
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
                        count: true, text: queryText || undefined, filter: queryFilter, sort: order,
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
    let filterID = $state("");
    let filterField = $derived(schema?.fields.find(f => f.id === filterID));
    let operator = $state<Filter["op"]>("eq");
    let operand = $state<JSONValue>(null), operandValid = $state(true);
    let unary = $derived(operator === "isNull" || operator === "isNotNull");
    function buildFilter() {
        if (!filterField || (!unary && (!operandValid || operand == null))) return;
        const clause: Filter = { fieldId: filterID, op: operator, ...(unary ? {} : { value: operand }) };
        filterDraft = JSON.stringify(clause, null, 2);
        applyFilter();
    }
    function applyFilter() {
        try { filter = filterDraft.trim() ? JSON.parse(filterDraft) as Filter : undefined; appliedText = text; resetPage(); refresh(); }
        catch { failed = true; }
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
        filterDraft = filter ? JSON.stringify(filter, null, 2) : "";
        appliedText = text = saved?.query.text ?? "";
        sort = saved?.query.sort ?? [];
        columns.showOnly(saved?.query.fields ?? []);
        resetPage();
        refresh();
    }
    async function saveView() {
        if (!schema || !viewName.trim()) return;
        const view: ViewSpec = { id: viewID || crypto.randomUUID().replaceAll("-", ""), name: viewName, kind: mode, query: { filter, text: appliedText || undefined, sort, fields: columns.visible.map(c => c.id), count: true }, groupField: mode === "board" ? groupField : undefined, dateField: mode === "calendar" ? dateField : undefined };
        await client.replaceViews({ collectionId, revision: schema.collection.revision, views: [...(views?.views.map(v => v.definition).filter(v => v.id !== view.id) ?? []), view] }); viewID = view.id;
    }
    let group = $derived(schema?.fields.find(f => f.id === groupField));
    let date = $derived(schema?.fields.find(f => f.id === dateField));
    let calendarRecords = $derived(result?.items.filter(r => date && typeof r.values[date.id] === "string").slice().sort((a, b) => String(a.values[dateField]).localeCompare(String(b.values[dateField]))) ?? []);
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
            <Select bind:value={mode} aria-label={labels.views}><option value="table">Table</option><option value="list">List</option><option value="board">Board</option><option value="gallery">Gallery</option><option value="calendar">Calendar</option></Select>
            {#if mode === "board"}<Select bind:value={groupField} aria-label={labels.columns}><option value="">—</option>{#each schema.fields.filter(f => f.kind === "select") as f}<option value={f.id}>{f.name}</option>{/each}</Select>{/if}
            {#if mode === "calendar"}<Select bind:value={dateField} aria-label={labels.columns}><option value="">—</option>{#each schema.fields.filter(f => f.kind === "date" || f.kind === "datetime") as f}<option value={f.id}>{f.name}</option>{/each}</Select>{/if}
            <Input aria-label={labels.name} placeholder={labels.name} bind:value={viewName} />
            <Button size="sm" variant="outline" disabled={writing || !viewName.trim()} onclick={() => void write(saveView)}>{labels.saveView}</Button>
        </div>
        <details><summary>{labels.find}</summary><div class="toolbar"><Input aria-label={labels.search} placeholder={labels.search} bind:value={text} /><Button size="sm" disabled={busy} onclick={applyFilter}>{labels.find}</Button><Button size="sm" variant="ghost" onclick={() => { filterDraft = ""; text = ""; applyFilter(); }}>{labels.reset}</Button></div>
            <div class="toolbar">
                <Select aria-label={labels.columns} value={filterID} onchange={event => {
                    filterID = event.currentTarget.value;
                    operator = "isNotNull"; operand = null; operandValid = true;
                }}>
                    <option value="">—</option>
                    {#each schema.fields as f}<option value={f.id}>{f.name}</option>{/each}
                </Select>
                {#if filterField}
                    <Select aria-label={labels.filter} bind:value={operator}>
                        {#each fieldRegistry[filterField.kind].operators.filter(op => !["between","in","notIn","has","hasAny","hasAll"].includes(op)) as op}
                            <option value={op}>{op}</option>
                        {/each}
                    </Select>
                    {#if !unary}
                        <FieldEditor field={filterField} value={operand} {locale} {resources} onchange={v => operand = v} onvalidity={v => operandValid = v}/>
                    {/if}
                    <Button size="sm" disabled={busy || (!unary && (!operandValid || operand == null))} onclick={buildFilter}>{labels.apply}</Button>
                {/if}
            </div>
            <Textarea aria-label={labels.filter} placeholder={'{"op":"eq","fieldId":"…","value":"…"}'} bind:value={filterDraft} /></details>
        <details><summary>{labels.columns}</summary><ColumnManager {columns} title={labels.columns} resetLabel={labels.reset} moveLabel={title => title} hint={locale === "ru" ? "Перетащите колонку или используйте стрелки" : "Drag a column or use arrow keys"} /></details>
        <div class="toolbar"><span>{labels.total}: {result?.total ?? "—"}</span>{#if selected.length}<Button size="sm" variant="outline" disabled={writing || dirty} onclick={() => confirming = true}>{labels.remove} ({selected.length})</Button>{/if}</div>
        {#if confirming}<div class="toolbar" role="alert"><Button disabled={writing || dirty} onclick={() => void write(remove)}>{labels.confirm}</Button><Button variant="ghost" disabled={writing} onclick={() => confirming = false}>{labels.cancel}</Button></div>{/if}
        <div class="body" class:inspecting={creating || !!active}>
            <section class="results">
                {#if mode === "table"}
                    <DataTable items={result?.items ?? []} columns={columns.visible} keyOf={r => r.id} sort={sort.length ? { column: sort[0].fieldId, direction: sort[0].descending ? "descending" : "ascending" } : undefined} sortBy={s => { sort = [{ fieldId: s.column, descending: s.direction === "descending" }]; resetPage(); }} selected={r => selected.includes(r.id)} selection={{ label: labels.select, render: selection }} actions={{ label: labels.properties, render: inspect }} aria-label={schema.collection.name}>
                        {#snippet cell(record, column)}
                            {@const field = schema!.fields.find(f => f.id === column.id)!}
                            {#if inline === record.id + ":" + field.id}
                                <FieldEditor {field} value={inlineValue} {locale} {resources} onchange={v => inlineValue = v} onvalidity={v => inlineValid = v} />
                                <Button size="xs" disabled={writing || !inlineValid} onclick={() => void write(async () => { await client.mutateCollections([{ collectionId, schemaRevision: schema!.collection.revision, operations: [{ kind: "update", id: record.id, revision: record.revision, values: { [field.id]: inlineValue } }] }]); inline = undefined; })}>{labels.apply}</Button><Button variant="ghost" size="xs" onclick={() => inline = undefined}>{labels.cancel}</Button>
                            {:else}
                                <button class="cell" disabled={writing || dirty || schema!.collection.archived} onclick={() => { inline = record.id + ":" + field.id; inlineValue = record.values[field.id] ?? null; }}><FieldValue {field} value={record.values[field.id]} {locale} {resources} /></button>
                            {/if}
                        {/snippet}
                    </DataTable>
                {:else if mode === "list"}
                    <ListView items={result?.items ?? []} keyOf={r => r.id}>{#snippet row(record)}<ListItem>{@render card(record)}</ListItem>{/snippet}</ListView>
                {:else if mode === "gallery"}
                    <GridView items={result?.items ?? []} keyOf={r => r.id} tile={card} />
                {:else if mode === "board" && group}
                    <Board columns={[{ value: "", label: labels.ungrouped }, ...(group.options ?? []).map(value => ({ value, label: group?.config?.optionLabels?.[value] ?? value }))]} items={result?.items ?? []} keyOf={r => r.id} columnOf={r => typeof r.values[groupField] === "string" ? r.values[groupField] as string : ""} {card} label={schema.collection.name} dragEnabled={!writing && !schema.collection.archived} onMove={(record, value) => void write(() => client.mutateCollections([{ collectionId, schemaRevision: schema!.collection.revision, operations: [{ kind: "update", id: record.id, revision: record.revision, values: { [groupField]: value || null } }] }]))} />
                {:else if mode === "calendar" && date}
                    {#each calendarRecords as record (record.id)}<div class="calendar-row"><time datetime={String(record.values[dateField])}><FieldValue field={date} value={record.values[dateField]} {locale} /></time>{@render card(record)}</div>{/each}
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
                        <h4>{labels.relations}</h4>{#each relations as rel}<p>{rel.target.owner}/{rel.target.type}/{rel.target.id}</p>{/each}
                        <h4>Backlinks</h4>{#each backlinks as rel}<p>{rel.collectionId}:{rel.recordId}</p>{/each}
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
    .calendar-row { display: grid; grid-template-columns: 9rem 1fr; gap: var(--milo-space-3); margin-block: var(--milo-space-2); }
    small { color: var(--muted-foreground); }
    @media (max-width: 760px) { .body.inspecting { grid-template-columns: 1fr; } }
</style>
