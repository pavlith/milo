<script lang="ts">
    import type { Snippet } from "svelte";
    import { groupBy } from "@milo-platform/view/grouping";
    import { Board } from "@milo-platform/view/board";
    import { ListView, ListItem } from "@milo-platform/view/list";
    import { GridView, GridTile } from "@milo-platform/view/grid";
    import { DataTable, type TableColumn } from "@milo-platform/view/table";
    import { boardKey, boardGroups, visibleProperties } from "./collection-layout";
    import type { CollectionRow } from "./collection-page";
    import type { CellValue, Collection, CollectionViewConfig, CollectionProperty, CollectionRelation, RollupDefinition } from "./collections";
    import { translator, type Locale } from "./i18n";

    let { collection, rows, config, relations, rollups, counts, computed, locale, compact = false,
        renderTitle, renderProperty, renderRelation, rowActions,createInGroup }: {
        collection: Collection; rows: CollectionRow[]; config: CollectionViewConfig;
        relations: CollectionRelation[]; rollups: RollupDefinition[];
        counts: Record<string, number>; computed: Record<string, number | null>; locale: Locale; compact?: boolean;
        renderTitle?: Snippet<[CollectionRow]>;
        renderProperty?: Snippet<[CollectionRow, CollectionProperty]>;
        renderRelation?: Snippet<[CollectionRow, CollectionRelation]>;
        rowActions?: Snippet<[CollectionRow]>;
 createInGroup?:Snippet<[string,CellValue]>;
    } = $props();
    let t = $derived(translator(locale));
    let layout = $derived(config.layout);
    let field = $derived(config.query.group);
    let properties = $derived(visibleProperties(collection.properties, config));
    let groups = $derived(field ? [...groupBy(rows, row => field === "title" ? row.title : row.values[field] ?? null)] : []);
    let boardColumns = $derived(boardGroups(rows, field, collection.properties).map(group => ({value:group.key,label:field ? label(group.value) : t("viewDefault")})));
    let columns = $derived<TableColumn[]>([
        {id:"title",title:t("recordTitle"),width:compact ? "12rem" : "16rem"},
        ...properties.map(p => ({id:p.id,title:p.name,width:compact ? "10rem" : "12rem"})),
        ...relations.map(r => ({id:"relation:"+r.id,title:r.name,width:compact ? "8rem" : "12rem"})),
        ...rollups.map(r => ({id:"rollup:"+r.id,title:r.name,width:compact ? "8rem" : "12rem"})),
    ]);
    function label(value: CellValue | undefined) {
        return value == null ? t("unset") : typeof value === "boolean" ? t(value ? "yes" : "no") : String(value);
    }
    function rollupText(row: CollectionRow, def: RollupDefinition) {
        if (!def.valid) return t("rollupInvalid");
        const value = computed[row.id+":"+def.id];
        if (value == null) return t("unset");
        return new Intl.NumberFormat(locale === "ru" ? "ru-RU" : "en-US", {maximumFractionDigits:6}).format(value) + (def.operation === "percent_true" ? "%" : "");
    }
</script>

<div class="collection-renderer" class:compact>
    {#if layout === "board"}
        <p role="status">{t("viewBoardPage")}</p>
        <Board columns={boardColumns} items={rows} columnOf={row => boardKey(row,field)} keyOf={row => row.id}
            label={collection.title} showCounts empty={t("viewNoResults")}>
            {#snippet columnActions(key)}{#if createInGroup}{@render createInGroup(field,JSON.parse(key) as CellValue)}{/if}{/snippet}
            {#snippet card(row)}{@render cardContent(row)}{/snippet}
        </Board>
    {:else if field}
        <p role="status">{t("viewPageGroup")}</p>
        {#each groups as [key, items] (key)}
            <h3>{label(key)}</h3>
            {@render renderRows(items)}
        {/each}
    {:else}
        {@render renderRows(rows)}
    {/if}
</div>

{#snippet titleValue(row: CollectionRow)}
    {#if renderTitle}{@render renderTitle(row)}{:else}{row.title}{/if}
{/snippet}
{#snippet propertyValue(row: CollectionRow, property: CollectionProperty)}
    {#if renderProperty}{@render renderProperty(row,property)}{:else}{label(row.values[property.id])}{/if}
{/snippet}
{#snippet relationValue(row: CollectionRow, relation: CollectionRelation)}
    {#if renderRelation}{@render renderRelation(row,relation)}{:else}{counts[row.id+":"+relation.id] ?? 0} · {t("relationCount")}{/if}
{/snippet}
{#snippet cardContent(row: CollectionRow)}
    <div class="record-card">
        <div class="record-title">{@render titleValue(row)}</div>
        {#each properties as property (property.id)}
            <div class="record-property"><span>{property.name}</span>{@render propertyValue(row,property)}</div>
        {/each}
        {#each relations as relation (relation.id)}
            <div class="record-property"><span>{relation.name}</span>{@render relationValue(row,relation)}</div>
        {/each}
        {#each rollups as rollup (rollup.id)}
            <div class="record-property"><span>{rollup.name}</span><span>{rollupText(row,rollup)}</span></div>
        {/each}
        {#if rowActions}<div class="controls">{@render rowActions(row)}</div>{/if}
    </div>
{/snippet}
{#snippet renderRows(items: CollectionRow[])}
    {#if layout === "list"}
        <ListView {items} keyOf={row => row.id} aria-label={collection.title}>
            {#snippet row(item)}<ListItem separator>{@render cardContent(item)}</ListItem>{/snippet}
        </ListView>
    {:else if layout === "grid"}
        <GridView {items} keyOf={row => row.id} minTileWidth="15rem" aria-label={collection.title}>
            {#snippet tile(item)}<GridTile>{@render cardContent(item)}</GridTile>{/snippet}
        </GridView>
    {:else}
        <DataTable {items} {columns} keyOf={row => row.id} aria-label={collection.title} minWidth={compact ? undefined : "32rem"} sticky={!compact}
            actions={rowActions ? {label:t("actions"),render:rowActions} : undefined}>
            {#snippet cell(row, column)}
                {#if column.id === "title"}{@render titleValue(row)}
                {:else if column.id.startsWith("rollup:")}
                    {@const rollup = rollups.find(item => "rollup:"+item.id === column.id)}
                    {#if rollup}<span>{rollupText(row,rollup)}</span>{/if}
                {:else if column.id.startsWith("relation:")}
                    {@const relation = relations.find(item => "relation:"+item.id === column.id)}
                    {#if relation}{@render relationValue(row,relation)}{/if}
                {:else}
                    {@const property = properties.find(item => item.id === column.id)}
                    {#if property}{@render propertyValue(row,property)}{/if}
                {/if}
            {/snippet}
        </DataTable>
    {/if}
{/snippet}

<style>
    .collection-renderer { min-width: 0; display: grid; gap: var(--milo-space-2); }
    .compact { max-width: 100%; }
    .record-card { display: grid; gap: var(--milo-space-1); min-width: 0; padding: var(--milo-space-2); overflow-wrap: anywhere; }
    .record-title { font-weight: 600; }
    .record-property { display: flex; align-items: center; flex-wrap: wrap; justify-content: space-between; gap: var(--milo-space-1); }
    .record-property > span { color: var(--muted-foreground); }
    .controls { display: flex; align-items: center; flex-wrap: wrap; gap: var(--milo-space-2); }
</style>
