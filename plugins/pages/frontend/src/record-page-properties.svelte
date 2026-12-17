<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { ResourceLink } from "@milo-platform/view/resources";
    import { resourceID } from "@milo-platform/plugin-ui/workspace";
    import { owner, type DocumentClient } from "./client";
    import { propertyKinds, type CollectionClient, type CollectionProperty, type CollectionRelation, type PropertyKind, type CellValue } from "./collections";
    import { applyRecordMutation, recordCellValue, type RecordMutation } from "./collection-mutations";
    import { readRecordPageProperties, type RecordPageProperties } from "./record-page-properties";
    import RelationPicker from "./relation-picker.svelte";
    import Backlinks from "./record-backlinks.svelte";
    import { translator, type Locale } from "./i18n";

    let { client, documents, id, locale, disabled, onDirty, onChanged, onDataChanged }: {
        client: CollectionClient; documents: DocumentClient; id: string; locale: Locale; disabled: boolean;
        onDirty: (value: boolean) => void; onChanged: () => void;
        onDataChanged: (listener: () => void) => () => void;
    } = $props();
    type Draft = Extract<RecordMutation, {mode:"cell" | "links"}> |
        {mode:"property"; id:string; name:string; kind:PropertyKind};
    let t = $derived(translator(locale));
    let kindLabels = $derived({text:t("cellText"), number:t("cellNumber"), checkbox:t("cellCheckbox"), date:t("cellDate"), reference:t("cellReference")});
    let snapshot = $state.raw<RecordPageProperties>();
    let draft = $state<Draft>();
    let loading = $state(true);
    let saving = $state(false);
    let failed = $state(false);
    let blocked = $state(false);
    let invalid = $state(false);
    let navigationFailed = $state(false);
    let pending = $state(false);
    let relationLoading = $state(false);
    let backlinkEpoch = $state(0);
    let alive = true;
    let scope: AbortController | undefined;
    let unavailable = $derived(disabled || loading || saving || relationLoading || failed || blocked || !!draft || !snapshot);
    let editingDisabled = $derived(disabled || saving || blocked);

    $effect(() => {
        const dirty = !!draft || saving || relationLoading;
        untrack(() => onDirty(dirty));
    });
    $effect(() => {
        if (pending && !draft && !saving && !relationLoading && !loading) {
            pending = false;
            untrack(() => { void load(); });
        }
    });

    async function load() {
        if (draft || saving || relationLoading) return;
        scope?.abort();
        const request = new AbortController();
        scope = request;
        loading = true; failed = false; blocked = false; pending = false;
        snapshot = undefined;
        try {
            const value = await readRecordPageProperties(client, id, request.signal);
            if (alive && !request.signal.aborted) { snapshot = value; backlinkEpoch++; }
        } catch { if (alive && !request.signal.aborted) failed = true; }
        finally { if (alive && scope === request) loading = false; }
    }

    function label(value: CellValue | undefined) {
        return value == null ? t("unset") : typeof value === "boolean" ? t(value ? "yes" : "no") : String(value);
    }
    function editCell(property: CollectionProperty) {
        if (unavailable || !snapshot) return;
        const row = snapshot.row, value = row.values[property.id];
        draft = {mode:"cell", row, property, value:value == null ? "" : String(value)};
        invalid = false; onDirty(true);
    }
    function addProperty() {
        if (unavailable || !snapshot || snapshot.collection.properties.length >= 32) return;
        draft = {mode:"property", id:resourceID(), name:"", kind:"text"};
        invalid = false; onDirty(true);
    }
    async function editLinks(relation: CollectionRelation) {
        if (unavailable || !snapshot) return;
        const {collection,row} = snapshot;
        scope?.abort();
        const request = new AbortController(); scope = request;
        relationLoading = true; invalid = false; onDirty(true);
        try {
            const targetIds = await client.relationLinks(collection,row.id,relation.id,request.signal);
            if (alive && !request.signal.aborted) draft = {mode:"links",row,relation,targetIds};
        } catch { if (alive && !request.signal.aborted) failed = true; }
        finally {
            if (alive && scope === request) { relationLoading = false; onDirty(!!draft); }
        }
    }
    async function commit(clear = false) {
        if (!draft || !snapshot || editingDisabled) return;
        const item = snapshot.collection, change = draft;
        try {
            if (change.mode === "cell") recordCellValue(change.property,change.value,clear);
            if (change.mode === "property" && (!change.name.trim() ||
                new TextEncoder().encode(change.name.trim()).length > 120 || /\p{Cc}/u.test(change.name)))
                throw Error("Invalid property");
        } catch { invalid = true; return; }
        saving = true; invalid = false; onDirty(true);
        try {
            if (change.mode === "property") {
                await client.saveProperty(item,{id:change.id,name:change.name.trim(),kind:change.kind},true);
            } else {
                await applyRecordMutation(client,item,change,clear);
            }
            onChanged();
            if (!alive) return;
            draft = undefined; saving = false; onDirty(false);
            await load();
        } catch { if (alive) { blocked = true; saving = false; } }
    }
    function cancel() {
        if (saving) return;
        draft = undefined; invalid = false; onDirty(false);
        void load();
    }
    async function openReference(uri: string) {
        navigationFailed = false;
        try { await documents.openReference(uri); }
        catch { if (alive) navigationFailed = true; }
    }
    function rollupText(def: RecordPageProperties["rollups"]["definitions"][number]) {
        if (!def.valid) return t("rollupInvalid");
        const value = snapshot?.rollups.values.find(item => item.recordId === id && item.rollupId === def.id)?.value;
        return value == null ? t("unset") : new Intl.NumberFormat(locale === "ru" ? "ru-RU" : "en-US", {maximumFractionDigits:6}).format(value) + (def.operation === "percent_true" ? "%" : "");
    }
    onMount(() => {
        const release = onDataChanged(() => { pending = true; });
        void load();
        return () => { alive = false; scope?.abort(); release(); onDirty(false); };
    });
</script>

<section class="record-properties" aria-label={t("properties")}>
    <div class="property-heading">
        <h2>{t("properties")}</h2>
        {#if snapshot}
            <Button size="sm" variant="ghost" disabled={disabled || saving || relationLoading || !!draft} onclick={() => void openReference("milo://"+owner+"/collection/"+snapshot?.collection.id)}>{snapshot.collection.title}</Button>
        {/if}
        <Button size="sm" variant="ghost" disabled={loading || saving || relationLoading || !!draft} onclick={() => void load()}>{t("reload")}</Button>
    </div>
    {#if loading || relationLoading}<p role="status">{t("loading")}</p>{/if}
    {#if failed}<p role="alert">{t("collectionFailed")}</p>{/if}
    {#if blocked}<p role="alert">{t("collectionWriteFailed")}</p>{/if}
    {#if navigationFailed}<p role="alert">{t("referenceFailed")}</p>{/if}
    {#if snapshot}
        {#each snapshot.collection.properties as property (property.id)}
            {@const value = snapshot.row.values[property.id]}
            <div class="property-row">
                <span>{property.name}</span>
                <div class="property-value">
                    {#if property.kind === "reference" && typeof value === "string"}
                        <ResourceLink label={value} address={value} subscribe={documents.subscribeResource} preview={documents.previewResource} {locale} open={() => void openReference(value)} />
                        <Button size="sm" variant="ghost" disabled={unavailable} onclick={() => editCell(property)}>{t("edit")}</Button>
                    {:else}
                        <Button size="sm" variant="ghost" disabled={unavailable} aria-label={property.name+": "+label(value)} onclick={() => editCell(property)}>{label(value)}</Button>
                    {/if}
                </div>
            </div>
        {/each}
        {#each snapshot.relations as relation (relation.id)}
            <div class="property-row">
                <span>{relation.name}</span>
                <Button size="sm" variant="ghost" disabled={unavailable} onclick={() => void editLinks(relation)}>{snapshot.counts.find(item => item.recordId === id && item.relationId === relation.id)?.count ?? 0} · {t("relationCount")}</Button>
            </div>
        {/each}
        {#each snapshot.rollups.definitions as def (def.id)}
            <div class="property-row"><span>{def.name}</span><span>{rollupText(def)}</span></div>
        {/each}
        <Button size="sm" variant="ghost" disabled={unavailable || snapshot.collection.properties.length >= 32} onclick={addProperty}>{t("propertyNew")}</Button>
    {/if}
    {#if draft}
        <div class="property-draft">
            {#if draft.mode === "cell"}
                <label>{draft.property.name}
                    {#if draft.property.kind === "checkbox"}
                        <select bind:value={draft.value} disabled={editingDisabled}>
                            <option value="">{t("unset")}</option><option value="true">{t("yes")}</option><option value="false">{t("no")}</option>
                        </select>
                    {:else if draft.property.kind === "text"}
                        <textarea bind:value={draft.value} disabled={editingDisabled} maxlength={2048}></textarea>
                    {:else if draft.property.kind === "date"}
                        <input type="date" bind:value={draft.value} disabled={editingDisabled} />
                    {:else}
                        <Input bind:value={draft.value} inputmode={draft.property.kind === "number" ? "decimal" : "text"} disabled={editingDisabled} />
                    {/if}
                </label>
                <Button size="sm" variant="outline" disabled={editingDisabled} onclick={() => void commit(true)}>{t("clear")}</Button>
            {:else if draft.mode === "links"}
                <span>{draft.relation.name}</span>
                <RelationPicker {client} {locale} target={draft.relation.targetCollectionId} exclude={id} single={draft.relation.cardinality === "one"} selected={draft.targetIds} disabled={editingDisabled}
                    onChange={(ids) => { if (draft?.mode === "links") draft.targetIds = ids; }}
                    onOpen={(target) => void openReference("milo://"+owner+"/record/"+target)} />
            {:else}
                <p>{t("recordPagePropertyScope")}</p>
                <label>{t("propertyName")}<Input bind:value={draft.name} maxlength={120} disabled={editingDisabled} /></label>
                <label>{t("propertyKind")}
                    <select bind:value={draft.kind} disabled={editingDisabled}>
                        {#each propertyKinds as kind (kind)}<option value={kind}>{kindLabels[kind]}</option>{/each}
                    </select>
                </label>
            {/if}
            {#if invalid}<p role="alert">{t("collectionInvalid")}</p>{/if}
            <div class="property-heading">
                <Button size="sm" disabled={editingDisabled} onclick={() => void commit()}>{t("save")}</Button>
                <Button size="sm" variant="ghost" disabled={saving} onclick={cancel}>{t(blocked ? "reload" : "cancel")}</Button>
            </div>
        </div>
    {/if}
    {#if snapshot}
        <details>
            <summary>{t("relationBacklinks")}</summary>
            {#key backlinkEpoch}<Backlinks {client} {locale} {id} disabled={saving || relationLoading || !!draft} onOpen={(target) => void openReference("milo://"+owner+"/record/"+target)} />{/key}
        </details>
    {/if}
</section>

<style>
    .record-properties { display:grid; gap:var(--milo-space-2); padding-block:var(--milo-space-2); border-bottom:1px solid var(--border); min-width:0; }
    .property-heading,.property-value { display:flex; flex-wrap:wrap; align-items:center; gap:var(--milo-space-2); min-width:0; }
    .property-heading h2 { font-size:.875rem; font-weight:600; }
    .property-row { display:grid; grid-template-columns:minmax(5rem, 11rem) minmax(0,1fr); align-items:center; gap:var(--milo-space-2); }
    .property-row > span:first-child { color:var(--muted-foreground); overflow-wrap:anywhere; }
    .property-row > :global(button) { justify-self:start; }
    .property-draft { display:grid; gap:var(--milo-space-2); border:1px solid var(--border); border-radius:var(--radius); padding:var(--milo-space-3); }
    label { display:grid; gap:var(--milo-space-1); }
    select,textarea,input[type="date"] { background:var(--background); color:var(--foreground); border:1px solid var(--border); border-radius:var(--radius); padding:var(--milo-space-2); min-width:0; }
    [role="alert"] { color:var(--destructive); }
</style>
