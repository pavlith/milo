<script lang="ts">
 import TemplatePicker from "./template-picker.svelte";
 import TemplateManagement from "./template-management.svelte";
 let managingTemplates=$state(false);let templateBusy=$state(false);
    import { onMount, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { resourceID } from "@milo-platform/plugin-ui/workspace";
    import CollectionRenderer from "./collection-renderer.svelte";
    import RecordPageOpenMenu from "./record-page-open-menu.svelte";
    import { duplicateRecordTitle } from "./record-page-navigation";
    import { ResourceLink } from "@milo-platform/view/resources";
    import type { DocumentClient, RecordPagePlacement } from "./client";
    import RelationPicker from "./relation-picker.svelte";
    import type { CollectionClient, CollectionProperty, CollectionRelation, CellValue } from "./collections";
    import type { CollectionRow } from "./collection-page";
    import { applyRecordMutation, recordCellValue, type RecordMutation } from "./collection-mutations";
    import { readEmbeddedCollection } from "./embedded-collection";
    import { translator, type Locale } from "./i18n";

    let { client, documents, collectionId, viewId, locale, disabled = false, onDirty, onChanged, onDataChanged }: {
        client: CollectionClient; documents: DocumentClient; collectionId: string; viewId: string | null; locale: Locale; disabled?: boolean;
        onDirty: (value: boolean) => void; onChanged: () => void; onDataChanged: (listener: () => void) => () => void;
    } = $props();
    let t = $derived(translator(locale));
    type Snapshot = Awaited<ReturnType<typeof readEmbeddedCollection>>;
    let snapshot = $state.raw<Snapshot>();
    let failed = $state(false), navigationFailed = $state(false), loading = $state(true);
    let saving = $state(false), blocked = $state(false), invalid = $state(false);
    let draft = $state<RecordMutation>();
    let refreshPending = $state(false);
    let alive = true;
    let scope: AbortController | undefined;
    let ready = $derived(snapshot?.status === "ready" ? snapshot : undefined);
    let locked = $derived(templateBusy || disabled || loading || saving || blocked || !!draft || failed || !ready);
    let counts = $derived(Object.fromEntries(ready?.counts.map(c => [c.recordId+":"+c.relationId,c.count]) ?? []));
    let computed = $derived(Object.fromEntries(ready?.rollups.values.map(c => [c.recordId+":"+c.rollupId,c.value]) ?? []));
    $effect(() => { const dirty = templateBusy || !!draft || saving; untrack(() => onDirty(dirty)); });
    $effect(() => {
        if (refreshPending && !templateBusy && !disabled && !loading && !saving && !draft && !blocked) {
            refreshPending = false;
            untrack(() => { void load(); });
        }
    });
    async function load(after = "", discard = false) {
        if (saving || (draft && !discard)) return;
        if (discard) { draft = undefined; blocked = false; invalid = false; }
        refreshPending = false;
        scope?.abort();
        const request = new AbortController(); scope = request;
        const cursor = ready && after ? {after,revision:ready.collection.revision,viewRevision:ready.saved?.revision ?? 0} : undefined;
        loading = true; failed = false; snapshot = undefined;
        try {
            const result = await readEmbeddedCollection(client,collectionId,viewId,request.signal,cursor);
            if (alive && !request.signal.aborted) snapshot = result;
        } catch { if (alive && !request.signal.aborted) failed = true; }
        finally { if (alive && scope === request) loading = false; }
    }
    function label(value: CellValue | undefined) {
        return value == null ? t("unset") : typeof value === "boolean" ? t(value ? "yes" : "no") : String(value);
    }
    function start(value: RecordMutation) {
        if (!locked) { invalid = false; draft = value; onDirty(true); }
    }
    function editTitle(row: CollectionRow) {
        start({mode:"record",record:{id:row.id,revision:row.revision,title:row.title,blockId:row.blockId}});
    }
    function editCell(row: CollectionRow, property: CollectionProperty) {
        const value = row.values[property.id];
        start({mode:"cell",row,property,value:value == null ? "" : String(value)});
    }
    async function editLinks(row: CollectionRow, relation: CollectionRelation) {
        if (locked || !ready) return;
        const item = ready.collection;
        scope?.abort();
        const request = new AbortController(); scope = request; loading = true;
        try {
            const targetIds = await client.relationLinks(item,row.id,relation.id,request.signal);
            if (alive && !request.signal.aborted) {
                draft = {mode:"links",row,relation,targetIds}; onDirty(true);
            }
        } catch { if (alive && !request.signal.aborted) failed = true; }
        finally { if (alive && scope === request) loading = false; }
    }
    async function save(clear = false) {
        if (!ready || !draft || loading || saving || blocked || disabled) return;
        const item = ready.collection, change = draft;
        invalid = false;
        try {
            if (change.mode === "cell") recordCellValue(change.property,change.value,clear);
            if (change.mode === "record" && (!change.record.title.trim() || new TextEncoder().encode(change.record.title.trim()).length > 220 || /\p{Cc}/u.test(change.record.title.trim()))) throw Error("Invalid title");
        } catch { invalid = true; return; }
        saving = true; onDirty(true);
        try {
            await applyRecordMutation(client,item,change,clear);
            // Notify other surfaces only after the backend commits.
            onChanged();
            if (!alive) return;
            draft = undefined; saving = false; onDirty(false);
            await load();
        } catch { if (alive) { blocked = true; saving = false; } }
    }
    function cancel() {
        if (saving || blocked) return;
        draft = undefined; invalid = false; onDirty(false);
    }
    async function duplicateRecord(row: CollectionRow) {
        if (locked || !ready) return;
        saving = true;
        navigationFailed = false;
        try {
            const id = await client.duplicateRecord(ready.collection,row,duplicateRecordTitle(row.title,t("recordDuplicateSuffix")));
            if (!alive) return;
            onChanged();
            // A nested editor must not attempt a host handoff while reporting a draft.
            if (!documents.dialog) await documents.openRecordPage(id);
        } catch { if (alive) navigationFailed = true; }
        finally { if (alive) { saving = false; await load(); } }
    }
    async function openRecordPage(row: CollectionRow, placement: RecordPagePlacement = "full") {
        if (locked || !ready) return;
        saving = true;
        navigationFailed = false;
        try {
            if (alive) await documents.openRecordPage(row.id, placement, ready.saved?.id);
        } catch { if (alive) navigationFailed = true; }
        finally { if (alive) { saving = false; await load(); } }
    }
    async function openCellReference(uri: string) {
        navigationFailed = false;
        try { await documents.openReference(uri); } catch { if (alive) navigationFailed = true; }
    }
    async function openCollection() {
        navigationFailed = false;
        try { await client.open(collectionId); } catch { if (alive) navigationFailed = true; }
    }
    onMount(() => {
        const release = onDataChanged(() => { refreshPending = true; });
        void load();
        return () => { alive = false; release(); scope?.abort(); onDirty(false); };
    });
</script>

<section class="embed" aria-label={t("embedPreview")} aria-busy={loading || saving}>
    <header>
        <div>
            <strong>{snapshot && snapshot.status !== "missing" ? snapshot.collection.title : t("embedPreview")}</strong>
            {#if ready?.saved}<small>{ready.saved.title}</small>{/if}
        </div>
        <div class="actions">
            <Button size="xs" variant="ghost" disabled={loading || saving || disabled || (!!draft && !blocked)} onclick={() => load("",true)}>{blocked ? t("collectionReload") : t("reload")}</Button>
            {#if ready}<TemplatePicker {client} {locale} collection={ready.collection} disabled={locked} onChoose={(template)=>start({mode:"record",record:{id:resourceID(),revision:0,title:"",blockId:"",templateId:template?.id,templateRevision:template?.revision}})} onManage={()=>{managingTemplates=true;}} {onChanged} onBusy={(value)=>{templateBusy=value;}}/>{/if}
            <Button size="xs" variant="outline" disabled={!snapshot || snapshot.status === "missing"} onclick={openCollection}>{t("collectionOpen")}</Button>
        </div>
    </header>
    {#if managingTemplates && ready}<TemplateManagement {client} {locale} collectionId={ready.collection.id} onBusy={(value)=>{templateBusy=value;}} {onChanged} onClose={()=>{managingTemplates=false;}}/>{/if}
    {#if loading}<p role="status">{t("loading")}</p>{/if}
    {#if failed}<p role="alert">{t("collectionFailed")}</p>
    {:else if snapshot?.status === "missing"}<p role="status">{t("collectionMissing")}</p>
    {:else if snapshot?.status === "viewMissing"}<p role="alert">{t("embedViewMissing")}</p>
    {:else if ready}
        {#if blocked}<p role="alert">{t("collectionWriteFailed")}</p>{/if}
        {#if draft}
            <section class="draft" aria-label={t("edit")}>
                {#if draft.mode === "record"}
                    <label>{t("recordTitle")}<Input bind:value={draft.record.title} disabled={saving || blocked || disabled} maxlength={220} /></label>
                {:else if draft.mode === "cell"}
                    <p>{draft.row.title} · {draft.property.name}</p>
                    <label>{t("cellValue")}
                        {#if draft.property.kind === "checkbox"}
                            <select bind:value={draft.value} disabled={saving || blocked || disabled}>
                                <option value="">{t("unset")}</option><option value="true">{t("yes")}</option><option value="false">{t("no")}</option>
                            </select>
                        {:else if draft.property.kind === "text"}
                            <textarea bind:value={draft.value} disabled={saving || blocked || disabled} maxlength={2048}></textarea>
                        {:else if draft.property.kind === "date"}
                            <input type="date" bind:value={draft.value} disabled={saving || blocked || disabled} />
                        {:else}
                            <input type="text" inputmode={draft.property.kind === "number" ? "decimal" : "text"} bind:value={draft.value} disabled={saving || blocked || disabled} />
                        {/if}
                    </label>
                    <Button size="sm" variant="outline" disabled={saving || blocked || disabled} onclick={() => save(true)}>{t("clear")}</Button>
                {:else if draft.mode === "links"}
                    <RelationPicker {client} {locale} target={draft.relation.targetCollectionId} single={draft.relation.cardinality === "one"}
                        selected={draft.targetIds} disabled={saving || blocked || disabled}
                        onChange={ids => { if (draft?.mode === "links") draft.targetIds = ids; }} />
                {:else}
                    <p>{t("confirmRemove")}: {draft.row.title}</p>
                {/if}
                {#if invalid}<p role="alert">{t("collectionInvalid")}</p>{/if}
                <div class="actions">
                    <Button size="sm" disabled={saving || blocked || disabled} onclick={() => save()}>{draft.mode === "delete" ? t("confirmRemove") : t("save")}</Button>
                    <Button size="sm" variant="outline" disabled={saving || blocked} onclick={cancel}>{t("cancel")}</Button>
                </div>
            </section>
        {/if}
        {#if ready.page.rows.length || ready.config.layout === "board"}
            <div class="preview">
                <CollectionRenderer collection={ready.collection} rows={ready.page.rows} config={ready.config}
                    relations={ready.relations} rollups={ready.rollups.definitions} {counts} {computed} {locale} compact>
                    {#snippet renderTitle(row)}<Button size="sm" variant="ghost" disabled={locked} onclick={() => editTitle(row)}>{row.title}</Button>{/snippet}
                    {#snippet renderProperty(row, property)}
                        {@const value = row.values[property.id]}
                        {#if property.kind === "reference" && typeof value === "string" && value}
                            <div class="actions">
                                <ResourceLink label={value} address={value} subscribe={documents.subscribeResource} preview={documents.previewResource} {locale} open={() => void openCellReference(value)} />
                                <Button size="xs" variant="ghost" disabled={locked} aria-label={row.title+" · "+property.name+" · "+t("edit")} onclick={() => editCell(row,property)}>{t("edit")}</Button>
                            </div>
                        {:else}
                            <Button size="sm" variant="ghost" disabled={locked} aria-label={row.title+" · "+property.name} onclick={() => editCell(row,property)}>{label(value)}</Button>
                        {/if}
                    {/snippet}
                    {#snippet renderRelation(row, relation)}<Button size="sm" variant="ghost" disabled={locked} onclick={() => editLinks(row,relation)}>{counts[row.id+":"+relation.id] ?? 0} · {t("relationCount")}</Button>{/snippet}
                    {#snippet rowActions(row)}<RecordPageOpenMenu {locale} size="xs" disabled={locked || documents.dialog} onOpen={(placement) => void openRecordPage(row,placement)} onDuplicate={() => void duplicateRecord(row)} /><Button size="xs" variant="ghost" disabled={locked} onclick={() => start({mode:"delete",row})}>{t("recordDelete")}</Button>{/snippet}
                </CollectionRenderer>
            </div>
        {:else}<p role="status">{t("viewNoResults")}</p>{/if}
        <div class="actions pagination">
            <Button size="xs" variant="outline" disabled={locked || !ready.after} onclick={() => load()}>{t("previous")}</Button>
            <Button size="xs" variant="outline" disabled={locked || !ready.page.next} onclick={() => load(ready?.page.next)}>{t("nextPage")}</Button>
        </div>
    {/if}
    {#if navigationFailed}<p role="alert">{t("navigationFailed")}</p>{/if}
</section>


{#snippet createInGroup(field:string,value:CellValue)}
 {#if ready?.collection}<TemplatePicker {client} {locale} collection={ready?.collection} disabled={locked} onChoose={(template)=>start({mode:"record",record:{id:resourceID(),revision:0,title:field==="title"?String(value??""):"",blockId:"",templateId:template?.id,templateRevision:template?.revision,changes:field&&field!=="title"?[{propertyId:field,value}]:[]}})} onManage={()=>{managingTemplates=true;}} {onChanged} onBusy={(value)=>{templateBusy=value;}}/>{/if}
{/snippet}
<style>
    .embed { border: 1px solid var(--border); border-radius: var(--radius); min-width: 0; overflow: hidden; background: var(--background); }
    header { display: flex; align-items: center; justify-content: space-between; gap: var(--milo-space-2); padding: var(--milo-space-2); flex-wrap: wrap; }
    header > div:first-child { display: grid; min-width: 0; overflow-wrap: anywhere; }
    small, p { color: var(--muted-foreground); }
    p { padding: var(--milo-space-2); }
    .actions { display: flex; gap: var(--milo-space-1); flex-wrap: wrap; }
    .pagination, .draft { padding: var(--milo-space-2); }
    .draft { display: grid; gap: var(--milo-space-2); border-top: 1px solid var(--border); }
    label { display: grid; gap: var(--milo-space-1); }
    select, textarea, input { border: 1px solid var(--border); background: var(--background); color: var(--foreground); padding: var(--milo-space-2); min-width: 0; }
    .preview { max-width: 100%; max-height: 22rem; overflow: auto; }
    [role="alert"] { color: var(--destructive); }
</style>
