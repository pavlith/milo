<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import { DataTable, type TableColumn } from "@milo-platform/view/table";
    import type { CollectionClient, CellValue } from "./collections";
    import { readEmbeddedCollection } from "./embedded-collection";
    import { translator, type Locale } from "./i18n";

    let { client, collectionId, viewId, locale }: { client: CollectionClient; collectionId: string; viewId: string | null; locale: Locale } = $props();
    let t = $derived(translator(locale));
    type Snapshot = Awaited<ReturnType<typeof readEmbeddedCollection>>;
    let snapshot = $state.raw<Snapshot>();
    let failed = $state(false);
    let navigationFailed = $state(false);
    let loading = $state(true);
    let refresh = $state(0);
    $effect(() => {
        void refresh;
        const request = new AbortController();
        const source = client, id = collectionId, view = viewId;
        loading = true; failed = false; snapshot = undefined;
        void readEmbeddedCollection(source, id, view, request.signal).then(result => {
            if (!request.signal.aborted) snapshot = result;
        }).catch(() => {
            if (!request.signal.aborted) failed = true;
        }).finally(() => {
            if (!request.signal.aborted) loading = false;
        });
        return () => request.abort();
    });
    let ready = $derived(snapshot?.status === "ready" ? snapshot : undefined);
    let columns = $derived<TableColumn[]>(ready ? [
        { id: "title", title: t("recordTitle"), width: "12rem" },
        ...ready.properties.map(p => ({id:p.id,title:p.name,width:"10rem"})),
        ...ready.relations.map(r => ({id:"relation:"+r.id,title:r.name,width:"8rem"})),
        ...ready.rollups.definitions.map(r => ({id:"rollup:"+r.id,title:r.name,width:"8rem"})),
    ] : []);
    let counts = $derived(new Map(ready?.counts.map(c => [c.recordId+":"+c.relationId,c.count] as const) ?? []));
    let computed = $derived(new Map(ready?.rollups.values.map(c => [c.recordId+":"+c.rollupId,c.value] as const) ?? []));
    function label(value: CellValue | undefined) {
        return value == null ? t("unset") : typeof value === "boolean" ? t(value ? "yes" : "no") : String(value);
    }
    async function openCollection() {
        navigationFailed = false;
        try { await client.open(collectionId); } catch { navigationFailed = true; }
    }
</script>

<section class="embed" aria-label={t("embedPreview")} aria-busy={loading}>
    <header>
        <div>
            <strong>{snapshot && snapshot.status !== "missing" ? snapshot.collection.title : t("embedPreview")}</strong>
            {#if ready?.saved}<small>{ready.saved.title} · {t("embedPreview")}</small>{/if}
        </div>
        <div class="actions">
            <Button size="xs" variant="ghost" disabled={loading} onclick={() => refresh++}>{t("reload")}</Button>
            <Button size="xs" variant="outline" disabled={!snapshot || snapshot.status === "missing"} onclick={openCollection}>{t("collectionOpen")}</Button>
        </div>
    </header>
    {#if loading}<p role="status">{t("loading")}</p>
    {:else if failed}<p role="alert">{t("collectionFailed")}</p>
    {:else if snapshot?.status === "missing"}<p role="status">{t("collectionMissing")}</p>
    {:else if snapshot?.status === "viewMissing"}<p role="alert">{t("embedViewMissing")}</p>
    {:else if ready}
        {#if ready.page.rows.length}
            <div class="preview">
                <DataTable items={ready.page.rows} {columns} keyOf={row => row.id} aria-label={ready.collection.title}>
                    {#snippet cell(row, column)}
                        {#if column.id === "title"}{row.title}
                        {:else if column.id.startsWith("relation:")}{counts.get(row.id+":"+column.id.slice(9)) ?? 0}
                        {:else if column.id.startsWith("rollup:")}
                            {@const id = column.id.slice(7)}
                            {@const def = ready?.rollups.definitions.find(r => r.id === id)}
                            {@const value = computed.get(row.id+":"+id)}
                            {#if !def?.valid}{t("rollupInvalid")}
                            {:else if value == null}{t("unset")}
                            {:else}{new Intl.NumberFormat(locale === "ru" ? "ru-RU" : "en-US",{maximumFractionDigits:6}).format(value)}{def.operation === "percent_true" ? "%" : ""}{/if}
                        {:else}{label(row.values[column.id])}{/if}
                    {/snippet}
                </DataTable>
            </div>
        {:else}<p role="status">{t("viewNoResults")}</p>{/if}
        {#if ready.page.next}<p>{t("embedMore")}</p>{/if}
    {/if}
    {#if navigationFailed}<p role="alert">{t("referenceFailed")}</p>{/if}
</section>

<style>
    .embed { border: 1px solid var(--border); border-radius: var(--radius); min-width: 0; overflow: hidden; background: var(--background); }
    header { display: flex; align-items: center; justify-content: space-between; gap: var(--milo-space-2); padding: var(--milo-space-2); flex-wrap: wrap; }
    header > div:first-child { display: grid; min-width: 0; overflow-wrap: anywhere; }
    small, p { color: var(--muted-foreground); }
    p { padding: var(--milo-space-2); }
    .actions { display: flex; gap: var(--milo-space-1); flex-wrap: wrap; }
    .preview { max-width: 100%; max-height: 22rem; overflow: auto; }
    [role="alert"] { color: var(--destructive); }
</style>
