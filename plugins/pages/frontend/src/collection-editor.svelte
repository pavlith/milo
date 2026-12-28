<script lang="ts">
 import TemplatePicker from "./template-picker.svelte";
 import TemplateManagement from "./template-management.svelte";
 let managingTemplates=$state(false);let templateBusy=$state(false);
    import { onMount, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Select } from "@milo-platform/ui/select";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { CollectionView } from "@milo-platform/plugin-ui/view";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import RollupOptions from "./rollup-options.svelte";
    import RelationPicker from "./relation-picker.svelte";
    import Backlinks from "./record-backlinks.svelte";
    import EmbedLocations from "./collection-embed-locations.svelte";
    import ViewOptions from "./collection-view-options.svelte";
    import CollectionRenderer from "./collection-renderer.svelte";
    import RecordPageOpenMenu from "./record-page-open-menu.svelte";
    import { duplicateRecordTitle } from "./record-page-navigation";
    import { ResourceLink } from "@milo-platform/view/resources";
    import { resourceID, validResourceID } from "@milo-platform/plugin-ui/workspace";
    import { parseResourceRef } from "@milo-platform/plugin-ui/resource";
    import { owner, type RecordPagePlacement, type DocumentClient, type Summary } from "./client";
    import { propertyKinds, type Collection, type CollectionClient, type CollectionProperty, type PropertyKind, type CellValue, type RecordWrite, type CollectionViewConfig, type CollectionRelation, type RelationCount, type Rollup, type RollupDefinition, type RollupValue } from "./collections";
    import { recordCellValue, applyRecordMutation } from "./collection-mutations";
    import { readCollectionPage, readReferencedRecord, type CollectionRow } from "./collection-page";
    import { translator, type Locale } from "./i18n";

    let { client, documents, locale, resource, onResourceAnchor, onDirty, onTitle, onChanged, onDataChanged, onCanonicalize, onClose }: {
        client: CollectionClient; documents: DocumentClient; locale: Locale; resource: string;
        onResourceAnchor: (listener: (value: string, acknowledge: () => void) => void) => () => void;
        onDirty: (value: boolean) => void; onTitle: (value: {en: string; ru: string}) => void;
        onChanged: () => void; onDataChanged: (listener: () => void) => () => void; onCanonicalize: (id: string) => Promise<boolean>; onClose: (resource: string) => Promise<boolean>;
    } = $props();
    let t = $derived(translator(locale));
    const initial = untrack(() => resource);
    const fresh = initial.startsWith("new:");
    const id = fresh ? initial.slice(4) : initial;
    let relations = $state.raw<CollectionRelation[]>([]);
    let counts = $state.raw<Record<string,number>>({});
    let rollups = $state.raw<RollupDefinition[]>([]);
    let computed = $state.raw<Record<string,number|null>>({});
    let linkedRollups = $state.raw<RollupDefinition[]>([]);
    let linkedComputed = $state.raw<Record<string,number|null>>({});
    let linkedRecordID = $state("");
    let pendingView = $state("");
    let linkedRow = $state.raw<CollectionRow>();
    let linkedCounts = $state.raw<Record<string,number>>({});
    let linkedFailed = $state(false);
    let linkedLoading = $state(false);
    let currentResource = initial;
    let collection = $state.raw<Collection>();
    let rows = $state.raw<CollectionRow[]>([]);
    const defaultConfig = (): CollectionViewConfig => ({version:1,layout:"table",query:{sort:[],group:""},columns:[],hidden:[]});
    let config = $state.raw<CollectionViewConfig>(defaultConfig());
    let view = $derived(config.query.filter || config.query.sort.length || config.query.group ? config.query : undefined);
    let savedViews = $state.raw<Summary[]>([]);
    let selectedView = $state("");
    let baseView = $state.raw<Summary>();
    let viewModified = $state(false);
    let viewBroken = $state(false);
    let viewNotice = $state(false);
    let viewReset = $state(false);
    let viewVersion = $state(0);
    let cursor = $state("");
    let next = $state("");
    let busy = $state(true);
    let blocked = $state(false);
    let failed = $state(false);
    let missing = $state(false);
    let invalid = $state(false);
    let canonicalFailed = $state(false);
    let navigationFailed = $state(false);
    let alive = true;
    let scope: AbortController | undefined;
    type Draft = { mode: "collection"; title: string }
        | { mode: "property"; id: string; name: string; kind: PropertyKind; create: boolean }
        | { mode: "record"; record: RecordWrite }
        | { mode: "cell"; row: CollectionRow; property: CollectionProperty; value: string }
        | { mode: "rollup"; rollup: Rollup }
        | { mode: "relation"; relation: CollectionRelation }
        | { mode: "links"; row: CollectionRow; relation: CollectionRelation; targetIds: string[] }
        | { mode: "view"; item: { id: string; revision: number }; title: string; config: CollectionViewConfig }
        | { mode: "delete"; target: "collection" | "record" | "property" | "view" | "relation" | "rollup"; rollup?: Rollup; relation?: CollectionRelation; row?: CollectionRow; property?: CollectionProperty; saved?: Summary };
    let draft = $state<Draft>();
    let kindLabels = $derived({text:t("cellText"), number:t("cellNumber"), checkbox:t("cellCheckbox"), date:t("cellDate"), reference:t("cellReference")});
    let refreshPending = $state(false);
    let locked = $derived(templateBusy || busy || blocked || !!draft || failed || missing || canonicalFailed);
    $effect(() => { const dirty = templateBusy || !!draft || busy && !!collection; untrack(() => onDirty(dirty)); });
    $effect(() => {
        if (refreshPending && !templateBusy && !busy && !draft && !blocked && !canonicalFailed) {
            refreshPending = false;
            untrack(() => { void load(""); });
        }
    });
    $effect(() => {
        const target = linkedRecordID, item = collection;
        linkedRow = undefined; linkedCounts = {}; linkedRollups = []; linkedComputed = {}; linkedFailed = false; linkedLoading = false;
        if (!target || !item || busy || failed || missing) return;
        if (!validResourceID(target)) { linkedFailed = true; return; }
        const request = new AbortController();
        linkedLoading = true;
        void (async () => {
            try {
                const row = await readReferencedRecord(client,item,target,request.signal);
                const values = await client.relationCounts(item,[row.id],request.signal);
                const result = await client.rollups(item,[row.id],request.signal);
                if (alive && !request.signal.aborted && linkedRecordID === target) {
                    linkedCounts = Object.fromEntries(values.map(value => [value.recordId+":"+value.relationId,value.count]));
                    linkedRollups = result.definitions; linkedComputed = rollupMap(result.values);
                    linkedRow = row;
                }
            } catch { if (alive && !request.signal.aborted && linkedRecordID === target) linkedFailed = true; }
            finally { if (alive && !request.signal.aborted && linkedRecordID === target) linkedLoading = false; }
        })();
        return () => request.abort();
    });

    $effect(() => {
        if (pendingView && !busy && !draft && !blocked && !failed && !missing && !canonicalFailed && collection) {
            const target = pendingView;
            pendingView = "";
            untrack(() => chooseView(target));
        }
    });

    function start(value: Draft) { if (!locked) { invalid = false; draft = value; } }
    function label(value: CellValue | undefined) {
        return value == null ? t("unset") : typeof value === "boolean" ? t(value ? "yes" : "no") : String(value);
    }
    async function canonicalize() {
        if (currentResource === id) return;
        try {
            canonicalFailed = !await onCanonicalize(id);
            if (!canonicalFailed) currentResource = id;
        } catch { canonicalFailed = true; }
    }
    function applyView(value: CollectionViewConfig) {
        if (busy || blocked || draft) return;
        config = value; viewModified = true; viewBroken = false; viewReset = false; viewNotice = false; void load("");
    }
    function chooseView(value: string) {
        if (busy || blocked || draft) return;
        selectedView = value; baseView = undefined; viewModified = false; viewBroken = false; viewReset = false; viewNotice = false;
        config = defaultConfig(); viewVersion++; void load("");
    }
    function saveView(asNew: boolean) {
        if (locked || viewBroken) return;
        const current = asNew ? undefined : baseView;
        start({mode:"view",item:current ? {id:current.id,revision:current.revision} : {id:resourceID(),revision:0},title:current?.title ?? "",config:structuredClone(config)});
    }
    async function load(after = "", discard = false) {
        if (!validResourceID(id)) { missing = true; busy = false; return; }
        scope?.abort();
        const request = new AbortController();
        scope = request;
        busy = true; failed = false; missing = false; invalid = false;
        if (discard) { draft = undefined; blocked = false; viewModified = false; viewBroken = false; viewReset = false; viewNotice = false; config = defaultConfig(); viewVersion++; }
        try {
            const item = await client.get(id, request.signal);
            if (!alive || request.signal.aborted) return;
            if (!item) {
                collection = undefined; rows = []; cursor = ""; next = "";
                if (fresh && currentResource === initial && !blocked) draft = {mode:"collection",title:""};
                else missing = true;
                return;
            }
            const relationList = await client.relations(item,request.signal);
            if (!alive || request.signal.aborted) return;
            const available = await client.views(item, request.signal);
            if (!alive || request.signal.aborted) return;
            savedViews = available;
            const active = available.find(saved => saved.id === selectedView);
            if (selectedView && !active) {
                selectedView = ""; baseView = undefined; viewModified = false; viewBroken = false; viewNotice = true;
                config = defaultConfig(); viewVersion++; after = "";
            } else if (active && !viewModified && (!baseView || baseView.revision !== active.revision || discard)) {
                const saved = await client.getView(item, active.id, request.signal);
                if (!alive || request.signal.aborted) return;
                if (!saved || saved.revision !== active.revision) throw Error("View changed");
                baseView = active;
                config = saved.valid ? saved.config : defaultConfig();
                viewBroken = !saved.valid; viewVersion++; after = "";
            }
            const fields = new Set(["title", ...item.properties.map(property => property.id)]);
            if ([config.query.filter?.field, ...config.query.sort.map(sort => sort.field), config.query.group, ...config.columns, ...config.hidden].some(field => field && !fields.has(field))) {
                config = defaultConfig(); viewVersion++; after = "";
                if (selectedView) viewBroken = true;
                else viewReset = true;
            }
            if (viewBroken) {
                const result = await client.rollups(item,[],request.signal);
                if (!alive || request.signal.aborted) return;
                collection = item; relations = relationList; rollups = result.definitions; computed = {}; counts = {}; rows = []; next = ""; cursor = "";
                onTitle({en:item.title,ru:item.title}); await canonicalize(); return;
            }
            // A page cursor belongs to a particular collection revision and view.
            const effective = collection?.revision === item.revision ? after : "";
            const page = await readCollectionPage(client, item, effective, request.signal, view);
            const recordIds = page.rows.map(row => row.id);
            const linkCounts = await client.relationCounts(item,recordIds,request.signal);
            const result = await client.rollups(item,recordIds,request.signal);
            if (!alive || request.signal.aborted) return;
            collection = item; relations = relationList; rollups = result.definitions; computed = rollupMap(result.values); setCounts(linkCounts); rows = page.rows; next = page.next; cursor = effective;
            onTitle({en:item.title,ru:item.title});
            await canonicalize();
        } catch { if (alive && !request.signal.aborted) failed = true; }
        finally { if (alive && scope === request) busy = false; }
    }
    function rollupMap(items: RollupValue[]) { return Object.fromEntries(items.map(item => [item.recordId+":"+item.rollupId,item.value])); }
    function rollupText(row: CollectionRow, def: RollupDefinition, linked = false) {
        if (!def.valid) return t("rollupInvalid");
        const value = (linked ? linkedComputed : computed)[row.id+":"+def.id];
        if (value == null) return t("unset");
        return new Intl.NumberFormat(locale === "ru" ? "ru-RU" : "en-US", {maximumFractionDigits: 6}).format(value) + (def.operation === "percent_true" ? "%" : "");
    }
    function setCounts(items: RelationCount[]) {
        counts = Object.fromEntries(items.map(item => [item.recordId+":"+item.relationId,item.count]));
    }
    async function editLinks(row: CollectionRow, relation: CollectionRelation) {
        if (locked || !collection) return;
        scope?.abort();
        const request = new AbortController(); scope = request; busy = true;
        try {
            const targetIds = await client.relationLinks(collection,row.id,relation.id,request.signal);
            if (!alive || request.signal.aborted) return;
            draft = {mode:"links",row,relation,targetIds}; invalid = false;
        } catch { if (alive && !request.signal.aborted) failed = true; }
        finally { if (alive && scope === request) busy = false; }
    }
    async function openCellReference(uri: string) {
        navigationFailed = false;
        try { await documents.openReference(uri); } catch { if (alive) navigationFailed = true; }
    }
    async function duplicateRecord(row: CollectionRow) {
        if (locked || !collection) return;
        busy = true;
        navigationFailed = false;
        try {
            const id = await client.duplicateRecord(collection,row,duplicateRecordTitle(row.title,t("recordDuplicateSuffix")));
            if (!alive) return;
            onChanged();
            await documents.openRecordPage(id);
        } catch { if (alive) navigationFailed = true; }
        finally { if (alive) { busy = false; await load(cursor); } }
    }
    async function openRecordPage(row: CollectionRow, placement: RecordPagePlacement, viewId?: string) {
        if (locked || !collection) return;
        busy = true;
        navigationFailed = false;
        try {
            if (alive) await documents.openRecordPage(row.id, placement, viewId);
        } catch { if (alive) navigationFailed = true; }
        finally { if (alive) { busy = false; await load(cursor); } }
    }
    async function openRecord(id: string) {
        navigationFailed = false;
        try { await documents.openReference("milo://"+owner+"/record/"+id); } catch { if (alive) navigationFailed = true; }
    }
    async function openCollection(id: string) {
        navigationFailed = false;
        try { await client.open(id); } catch { if (alive) navigationFailed = true; }
    }
    function editCell(row: CollectionRow, property: CollectionProperty) {
        const value = row.values[property.id];
        start({mode:"cell",row,property,value:value == null ? "" : String(value)});
    }
    async function save(clear = false) {
        if (!draft || busy || blocked || failed || missing) return;
        const change = draft, item = collection;
        let blockId = "";
        if (change.mode === "cell") {
            try { recordCellValue(change.property, change.value, clear); }
            catch { invalid = true; return; }
        }
        if (change.mode === "record") {
            const raw = change.record.blockId.trim(), parsed = parseResourceRef(raw);
            blockId = parsed?.owner === owner && parsed.type === "block" ? parsed.id : raw;
            if (!change.record.title.trim() || (blockId && !validResourceID(blockId))) { invalid = true; return; }
        }
        if (((change.mode === "collection" || change.mode === "view") && !change.title.trim()) || (change.mode === "property" && !change.name.trim())) { invalid = true; return; }
        if (change.mode === "relation" && (!change.relation.name.trim() || !validResourceID(change.relation.targetCollectionId))) { invalid = true; return; }
        if (change.mode === "rollup" && (!change.rollup.name.trim() || !relations.some(r => r.id === change.rollup.relationId) || (change.rollup.operation !== "count" && !validResourceID(change.rollup.propertyId)))) { invalid = true; return; }
        if (!item && change.mode !== "collection") return;
        busy = true; invalid = false;
        try {
            if (change.mode === "collection") await client.save({id,revision:item?.revision ?? 0},change.title.trim());
            else if (item) {
                if (change.mode === "rollup") await client.saveRollup(item,{...change.rollup,name:change.rollup.name.trim()});
                else if (change.mode === "relation") await client.saveRelation(item,{...change.relation,name:change.relation.name.trim()});
                else if (change.mode === "links") await applyRecordMutation(client,item,change);
                else if (change.mode === "view") {
                    await client.saveView(item,change.item,change.title.trim(),change.config);
                    if (!alive) return;
                    selectedView = change.item.id; baseView = undefined; viewModified = false; viewBroken = false;
                } else if (change.mode === "property") await client.saveProperty(item,change,change.create);
                else if (change.mode === "record") await applyRecordMutation(client,item,{mode:"record",record:{...change.record,blockId}});
                else if (change.mode === "cell") await applyRecordMutation(client,item,change,clear);
                else if (change.target === "view" && change.saved) {
                    await client.removeView(item,change.saved);
                    if (!alive) return;
                    selectedView = ""; baseView = undefined; viewModified = false; viewBroken = false; config = defaultConfig(); viewVersion++;
                }
                else if (change.target === "rollup" && change.rollup) await client.removeRollup(item,change.rollup);
                else if (change.target === "relation" && change.relation) await client.removeRelation(item,change.relation);
                else if (change.target === "record" && change.row) {
                    await applyRecordMutation(client,item,{mode:"delete",row:change.row});
                    if (linkedRecordID === change.row.id) linkedRecordID = "";
                }
                else if (change.target === "property" && change.property) await client.removeProperty(item,change.property.id);
                else if (change.target === "collection") {
                    await client.remove(item);
                    if (!alive) return;
                    draft = undefined; collection = undefined; rows = []; missing = true; busy = false;
                    onDirty(false); onChanged(); await onClose(currentResource); return;
                }
            }
            if (!alive) return;
            draft = undefined;
            onDirty(false);
            onChanged();
            await load("");
        } catch {
            if (alive) { blocked = true; busy = false; }
        }
    }
    async function openBlock(row: CollectionRow) {
        if (!row.blockId || busy) return;
        navigationFailed = false;
        try {
            const target = await documents.locateBlock(row.blockId);
            if (!target || target.id !== row.blockId) throw Error("Missing block");
            if (alive) await documents.openBlock(target.documentId,row.blockId);
        } catch { if (alive) navigationFailed = true; }
    }
    onMount(() => {
        const stopAnchor = onResourceAnchor((value, acknowledge) => {
            if (value.startsWith("view:")) {
                const target = value.slice(5);
                if (validResourceID(target)) {
                    linkedRecordID = "";
                    pendingView = target;
                }
            } else {
                pendingView = "";
                linkedRecordID = value;
            }
            acknowledge();
        });
        const release = onDataChanged(() => { refreshPending = true; });
        void load();
        return () => { alive = false; release(); stopAnchor(); scope?.abort(); };
    });
</script>
<div class="collection-page" aria-busy={busy}>
    <Toolbar aria-label={t("collections")}>
        <Button size="sm" variant="outline" disabled={busy} onclick={() => load("",true)}>{draft ? t("collectionReload") : t("reload")}</Button>
        {#if collection}
            <TemplatePicker {client} {locale} {collection} disabled={locked} onChoose={(template)=>start({mode:"record",record:{id:resourceID(),revision:0,title:"",blockId:"",templateId:template?.id,templateRevision:template?.revision}})} onManage={()=>{managingTemplates=true;}} {onChanged} onBusy={(value)=>{templateBusy=value;}}/>
            <Button size="sm" variant="outline" disabled={locked || collection.properties.length >= 32} onclick={() => start({mode:"property",id:resourceID(),name:"",kind:"text",create:true})}>{t("propertyNew")}</Button>
            <Button size="sm" variant="outline" disabled={locked} onclick={() => start({mode:"collection",title:collection!.title})}>{t("rename")}</Button>
            <Button size="sm" variant="outline" disabled={locked} onclick={() => start({mode:"delete",target:"collection"})}>{t("collectionDelete")}</Button>
        {/if}
    </Toolbar>
    {#if managingTemplates && collection}<TemplateManagement {client} {locale} collectionId={collection.id} onBusy={(value)=>{templateBusy=value;}} {onChanged} onClose={()=>{managingTemplates=false;}}/>{/if}
    {#if busy && (!collection || missing || viewBroken)}<InlineStatus message={t("loading")} />{/if}
    {#if blocked}<InlineStatus tone="error" message={t("collectionWriteFailed")} />{/if}
    {#if failed}<InlineStatus tone="error" message={t("collectionFailed")} />{/if}
    {#if missing}<InlineStatus tone="error" message={t("collectionMissing")} />{/if}
    {#if canonicalFailed}
        <InlineStatus tone="error" message={t("collectionCanonical")} />
        <Button size="sm" disabled={busy} onclick={canonicalize}>{t("retry")}</Button>
    {/if}
    {#if navigationFailed}<InlineStatus tone="error" message={t("navigationFailed")} />{/if}
    {#if collection}
        <h2>{collection.title}</h2>
        <p class="address">milo://{owner}/collection/{collection.id}</p>
        <details>
            <summary>{t("embedLocations")}</summary>
            {#key collection.id}<EmbedLocations {client} {documents} {locale} collectionId={collection.id} disabled={locked} {onDataChanged} />{/key}
        </details>
        {#if linkedRecordID}
            <section class="draft" aria-label={t("linkedRecord")}>
                <div class="controls">
                    <h3>{t("linkedRecord")}</h3>
                    <Button size="sm" variant="ghost" onclick={() => { linkedRecordID = ""; }}>{t("dismissRecord")}</Button>
                </div>
                {#if linkedLoading || busy}<p role="status">{t("loading")}</p>
                {:else if linkedFailed || !linkedRow}<p role="alert">{t("linkedRecordMissing")}</p>
                {:else}
                    {@const row = linkedRow}
                    {@render editTitle(row)}
                    <p class="address">milo://{owner}/record/{row.id}</p>
                    {#each collection.properties as property (property.id)}
                        <div class="record-property"><span>{property.name}</span>{@render propertyValue(row,property)}</div>
                    {/each}
                    {#each relations as relation (relation.id)}
                        <div class="record-property"><span>{relation.name}</span>{@render relationValue(row,relation,true)}</div>
                    {/each}
                    {#each linkedRollups as rollup (rollup.id)}
                        <div class="record-property"><span>{rollup.name}</span><span>{rollupText(row,rollup,true)}</span></div>
                    {/each}
                    <div class="controls">{@render rowActions(row)}</div>
                    {#key row.id+":"+collection.revision}<Backlinks {client} {locale} id={row.id} disabled={locked} onOpen={openRecord} />{/key}
                {/if}
            </section>
        {/if}
        <div class="controls">
            <label>{t("viewSaved")}
                <select value={selectedView} disabled={busy || blocked || !!draft} onchange={(event) => chooseView(event.currentTarget.value)}>
                    <option value="">{t("viewDefault")}</option>
                    {#each savedViews as saved (saved.id)}<option value={saved.id}>{saved.title}</option>{/each}
                </select>
            </label>
            {#if selectedView && baseView}
                <Button size="sm" disabled={locked || viewBroken} onclick={() => saveView(false)}>{t("viewSave")}</Button>
                <Button size="sm" variant="outline" disabled={locked} onclick={() => start({mode:"delete",target:"view",saved:baseView})}>{t("viewDelete")}</Button>
            {/if}
            <Button size="sm" variant="outline" disabled={locked || viewBroken || savedViews.length >= 24} onclick={() => saveView(true)}>{t("viewSaveAs")}</Button>
        </div>
        {#if selectedView && baseView}<p class="address">milo://{owner}/view/{selectedView}</p>{/if}
        {#if viewModified}<p role="status">{t("viewTemporary")}</p>{/if}
        {#if viewBroken}<p role="alert">{t("viewBroken")}</p>{/if}
        {#if viewNotice}<p role="status">{t("viewRemoved")}</p>{/if}
        {#key viewVersion}
            <ViewOptions {collection} {locale} {config} disabled={locked && !failed || busy || blocked || !!draft} onApply={applyView} />
        {/key}
        {#if viewReset}<p role="status">{t("viewResetSchema")}</p>{/if}
        <details>
            <summary>{t("properties")}</summary>
            {#each collection.properties as property (property.id)}
                <div class="property">
                    <span>{property.name} · {kindLabels[property.kind]}</span>
                    <Button size="sm" variant="ghost" disabled={locked} onclick={() => start({mode:"property",...property,create:false})}>{t("rename")}</Button>
                    <Button size="sm" variant="ghost" disabled={locked} onclick={() => start({mode:"delete",target:"property",property})}>{t("propertyDelete")}</Button>
                </div>
            {/each}
        </details>
        <details>
            <summary>{t("relations")}</summary>
            <Button size="sm" disabled={locked || relations.length >= 16} onclick={() => start({mode:"relation",relation:{id:resourceID(),revision:0,name:"",targetCollectionId:"",cardinality:"many"}})}>{t("relationNew")}</Button>
            {#each relations as relation (relation.id)}
                <div class="property">
                    <span>{relation.name} · {t(relation.cardinality === "one" ? "relationOne" : "relationMany")}</span>
                    <Button size="sm" variant="ghost" disabled={locked} onclick={() => openCollection(relation.targetCollectionId)}>{t("relationCollectionOpen")}</Button>
                    <Button size="sm" variant="ghost" disabled={locked} onclick={() => start({mode:"relation",relation:{...relation}})}>{t("rename")}</Button>
                    <Button size="sm" variant="ghost" disabled={locked} onclick={() => start({mode:"delete",target:"relation",relation})}>{t("relationDelete")}</Button>
                </div>
            {/each}
        </details>
        <details>
            <summary>{t("rollups")}</summary>
            <p>{t("rollupLive")}</p>
            <Button size="sm" disabled={locked || rollups.length >= 16 || !relations.length} onclick={() => start({mode:"rollup",rollup:{id:resourceID(),revision:0,name:"",relationId:relations[0]?.id ?? "",propertyId:"",operation:"count"}})}>{t("rollupNew")}</Button>
            {#each rollups as rollup (rollup.id)}
                <div class="property">
                    <span>{rollup.name} · {rollup.operation.toUpperCase()}{rollup.valid ? "" : " · "+t("rollupInvalid")}</span>
                    <Button size="sm" variant="ghost" disabled={locked} onclick={() => start({mode:"rollup",rollup:{id:rollup.id,revision:rollup.revision,name:rollup.name,relationId:rollup.relationId,propertyId:rollup.propertyId,operation:rollup.operation}})}>{t("edit")}</Button>
                    <Button size="sm" variant="ghost" disabled={locked} onclick={() => start({mode:"delete",target:"rollup",rollup})}>{t("rollupDelete")}</Button>
                </div>
            {/each}
        </details>
    {/if}
    {#if draft}
        <section class="draft" aria-label={t("edit")}>
            {#if draft.mode === "collection"}
                {@const current = draft}
                <FormField label={t("collectionTitle")}>{#snippet children(control)}<Input {...control} bind:value={current.title} disabled={busy || blocked} maxlength={220} />{/snippet}</FormField>
            {:else if draft.mode === "rollup"}
                <RollupOptions {client} {locale} {relations} rollup={draft.rollup} disabled={busy || blocked} onChange={(value) => { if (draft?.mode === "rollup") draft.rollup = value; }} />
            {:else if draft.mode === "relation"}
                {@const current = draft}
                <FormField label={t("relationName")}>{#snippet children(control)}<Input {...control} bind:value={current.relation.name} disabled={busy || blocked} maxlength={120} />{/snippet}</FormField>
                {#if draft.relation.revision === 0}
                    <FormField label={t("relationCardinality")}>
                        {#snippet children(control)}<Select {...control} bind:value={current.relation.cardinality} disabled={busy || blocked}>
                            <option value="one">{t("relationOne")}</option><option value="many">{t("relationMany")}</option>
                        </Select>{/snippet}
                    </FormField>
                    <RelationPicker {client} {locale} single selected={draft.relation.targetCollectionId ? [draft.relation.targetCollectionId] : []} disabled={busy || blocked} onChange={(ids) => { if (draft?.mode === "relation") draft.relation.targetCollectionId = ids[0] ?? ""; }} />
                {:else}
                    <p>{t("relationTarget")}: {draft.relation.targetCollectionId} · {t(draft.relation.cardinality === "one" ? "relationOne" : "relationMany")}</p>
                {/if}
            {:else if draft.mode === "links"}
                <p>{draft.row.title} · {draft.relation.name}</p>
                <RelationPicker {client} {locale} target={draft.relation.targetCollectionId} exclude={draft.row.id} single={draft.relation.cardinality === "one"} selected={draft.targetIds} disabled={busy || blocked}
                    onChange={(ids) => { if (draft?.mode === "links") draft.targetIds = ids; }} onOpen={openRecord} />
            {:else if draft.mode === "view"}
                {@const current = draft}
                <FormField label={t("viewTitle")}>{#snippet children(control)}<Input {...control} bind:value={current.title} disabled={busy || blocked} maxlength={220} />{/snippet}</FormField>
            {:else if draft.mode === "property"}
                {@const current = draft}
                <FormField label={t("propertyName")}>{#snippet children(control)}<Input {...control} bind:value={current.name} disabled={busy || blocked} maxlength={120} />{/snippet}</FormField>
                <FormField label={t("propertyKind")}>
                        {#snippet children(control)}<Select {...control} bind:value={current.kind} disabled={busy || blocked || !current.create}>
                        {#each propertyKinds as kind (kind)}<option value={kind}>{kindLabels[kind]}</option>{/each}
                    </Select>{/snippet}
                    </FormField>
            {:else if draft.mode === "record"}
                <label>{t("recordTitle")}<Input bind:value={draft.record.title} disabled={busy || blocked} maxlength={220} /></label>
                <label>{t("binding")}<Input bind:value={draft.record.blockId} disabled={busy || blocked} maxlength={96} /></label>
            {:else if draft.mode === "cell"}
                <p>{draft.row.title} · {draft.property.name}</p>
                <label>{t("cellValue")}
                    {#if draft.property.kind === "checkbox"}
                        <select bind:value={draft.value} disabled={busy || blocked}>
                            <option value="">{t("unset")}</option><option value="true">{t("yes")}</option><option value="false">{t("no")}</option>
                        </select>
                    {:else if draft.property.kind === "text"}
                        <textarea bind:value={draft.value} disabled={busy || blocked} maxlength={2048}></textarea>
                    {:else}
                        {#if draft.property.kind === "date"}
                            <input type="date" bind:value={draft.value} disabled={busy || blocked} />
                        {:else}
                            <input type="text" inputmode={draft.property.kind === "number" ? "decimal" : "text"} bind:value={draft.value} disabled={busy || blocked} />
                        {/if}
                    {/if}
                </label>
                <Button size="sm" variant="outline" disabled={busy || blocked} onclick={() => save(true)}>{t("clear")}</Button>
            {:else}
                <p>{t("confirmRemove")}: {draft.row?.title ?? draft.property?.name ?? draft.saved?.title ?? draft.relation?.name ?? draft.rollup?.name ?? collection?.title}</p>
            {/if}
            {#if invalid}<InlineStatus tone="error" message={t("collectionInvalid")} />{/if}
            <div class="controls">
                <Button size="sm" disabled={busy || blocked || failed || missing} onclick={() => save()}>{draft.mode === "delete" ? t("confirmRemove") : draft.mode === "collection" ? t("collectionSave") : draft.mode === "property" ? t("propertySave") : draft.mode === "view" ? t("viewSave") : draft.mode === "rollup" ? t("rollupSave") : draft.mode === "relation" ? t("relationSave") : draft.mode === "links" ? t("relationLinksSave") : t("recordSave")}</Button>
                <Button size="sm" variant="outline" disabled={busy || blocked || !collection} onclick={() => { draft = undefined; invalid = false; }}>{t("cancel")}</Button>
            </div>
        </section>
    {/if}
    {#if collection && !failed && !missing && !viewBroken}
        <CollectionView page={{ items: rows, loading: busy, loaded: true, failed: false }}
            loading={t("loading")} failed={t("collectionFailed")} empty={t("recordEmpty")}
            searching={!!view} noResults={t("viewNoResults")} feedbackAfter>
            {#snippet retry()}<Button size="sm" variant="outline" onclick={() => load(cursor)}>{t("retry")}</Button>{/snippet}
            {#snippet pagination()}
                <Toolbar>
                    <Button size="sm" variant="outline" disabled={locked || !cursor} onclick={() => load("")}>{t("previous")}</Button>
                    <Button size="sm" variant="outline" disabled={locked || !next} onclick={() => load(next)}>{t("nextPage")}</Button>
                </Toolbar>
            {/snippet}
            <CollectionRenderer {collection} {rows} {config} {relations} {rollups} {counts} {computed} {locale}
                renderTitle={editTitle} renderProperty={propertyValue} renderRelation={relationValue} rowActions={viewRowActions} {createInGroup} />
        </CollectionView>
    {/if}
</div>
{#snippet editTitle(row: CollectionRow)}
    <Button size="sm" variant="ghost" disabled={locked} onclick={() => start({mode:"record",record:{id:row.id,revision:row.revision,title:row.title,blockId:row.blockId}})}>{row.title}</Button>
{/snippet}
{#snippet propertyValue(row: CollectionRow, property: CollectionProperty)}
    {@const value = row.values[property.id]}
    {#if property.kind === "reference" && typeof value === "string" && value}
        <div class="controls">
            <ResourceLink label={value} address={value} subscribe={documents.subscribeResource} preview={documents.previewResource} {locale} open={() => void openCellReference(value)} />
            <Button size="xs" variant="ghost" disabled={locked} aria-label={row.title + " · " + property.name + " · " + t("edit")} onclick={() => editCell(row,property)}>{t("edit")}</Button>
        </div>
    {:else}
        <Button size="sm" variant="ghost" disabled={locked} aria-label={row.title + " · " + property.name + ": " + label(value)} onclick={() => editCell(row,property)}>{label(value)}</Button>
    {/if}
{/snippet}
{#snippet relationValue(row: CollectionRow, relation: CollectionRelation, linked = false)}
    <Button size="sm" variant="ghost" disabled={locked} aria-label={row.title+" · "+relation.name+" · "+t("relationCount")} onclick={() => editLinks(row,relation)}>{(linked ? linkedCounts : counts)[row.id+":"+relation.id] ?? 0} · {t("relationCount")}</Button>
{/snippet}
{#snippet viewRowActions(row: CollectionRow)}
    {@render rowActions(row, viewModified ? undefined : baseView?.id)}
{/snippet}
{#snippet rowActions(row: CollectionRow, viewId?: string)}
    <RecordPageOpenMenu {locale} size="sm" disabled={locked} onOpen={(placement) => void openRecordPage(row,placement,viewId)} onDuplicate={() => void duplicateRecord(row)} />
    {#if linkedRecordID !== row.id}<Button size="sm" variant="ghost" disabled={locked} onclick={() => { linkedRecordID = row.id; }}>{t("relationOpen")}</Button>{/if}
    {#if row.blockId}<Button size="sm" variant="ghost" disabled={busy} onclick={() => openBlock(row)}>{t("openBlock")}</Button>{/if}
    <Button size="sm" variant="ghost" disabled={locked} onclick={() => start({mode:"delete",target:"record",row})}>{t("recordDelete")}</Button>
{/snippet}

{#snippet createInGroup(field:string,value:CellValue)}
 {#if collection}<TemplatePicker {client} {locale} collection={collection} disabled={locked} onChoose={(template)=>start({mode:"record",record:{id:resourceID(),revision:0,title:field==="title"?String(value??""):"",blockId:"",templateId:template?.id,templateRevision:template?.revision,changes:field&&field!=="title"?[{propertyId:field,value}]:[]}})} onManage={()=>{managingTemplates=true;}} {onChanged} onBusy={(value)=>{templateBusy=value;}}/>{/if}
{/snippet}
<style>
    .collection-page { display: flex; flex-direction: column; gap: var(--milo-space-2); padding: var(--milo-space-3); min-width: 0; height: 100%; overflow: auto; }
    .address { overflow-wrap: anywhere; color: var(--muted-foreground); }
    .draft { display: grid; gap: var(--milo-space-2); border: var(--milo-border-width) solid var(--border); padding: var(--milo-space-3); }
    label { display: grid; gap: var(--milo-space-1); }
    select, textarea, input { border: var(--milo-border-width) solid var(--border); background: var(--background); color: var(--foreground); padding: var(--milo-space-2); min-width: 0; }
    .record-property { display: flex; align-items: center; flex-wrap: wrap; justify-content: space-between; gap: var(--milo-space-1); }
    .record-property > span { color: var(--muted-foreground); }
    .property, .controls { display: flex; align-items: center; flex-wrap: wrap; gap: var(--milo-space-2); }
</style>
