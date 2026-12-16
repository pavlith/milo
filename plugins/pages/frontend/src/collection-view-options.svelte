<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { collectionLayouts, validCellValue, type CollectionLayout, type Collection, type CollectionViewConfig, type ViewOperator, type ViewSort, type CellValue, type PropertyKind } from "./collections";
    import { translator, type Locale } from "./i18n";
    import { untrack } from "svelte";
    let { collection, locale, disabled, config, onApply }: {
        collection: Collection; locale: Locale; disabled: boolean; config: CollectionViewConfig;
        onApply: (value: CollectionViewConfig) => void;
    } = $props();
    let t = $derived(translator(locale));
    const initial = untrack(() => config.query);
    let layout = $state<CollectionLayout>(untrack(() => config.layout));
    let layoutLabels = $derived({table:t("viewTable"),board:t("viewBoard"),list:t("viewList"),grid:t("viewGrid")});
    let ordered = $state(untrack(() => [...config.columns, ...collection.properties.map(p => p.id).filter(id => !config.columns.includes(id))]));
    let hidden = $state(untrack(() => [...config.hidden]));
    let columnIds = $derived([...ordered.filter(id => collection.properties.some(p => p.id === id)), ...collection.properties.map(p => p.id).filter(id => !ordered.includes(id))]);
    function move(id: string, delta: number) {
        const ids = [...columnIds], index = ids.indexOf(id), target = index + delta;
        if (target < 0 || target >= ids.length) return;
        [ids[index], ids[target]] = [ids[target], ids[index]];
        ordered = ids;
    }
    function toggle(id: string) { hidden = hidden.includes(id) ? hidden.filter(value => value !== id) : [...hidden,id]; }
    let fields = $derived([{id:"title",name:t("recordTitle"),kind:"text" as PropertyKind},...collection.properties]);
    let filter = $state(initial?.filter?.field ?? "");
    let operator = $state<ViewOperator>(initial?.filter?.operator ?? "eq");
    let value = $state(initial?.filter?.value == null ? "" : String(initial.filter.value));
    let first = $state(initial?.sort[0]?.field ?? "");
    let second = $state(initial?.sort[1]?.field ?? "");
    let third = $state(initial?.sort[2]?.field ?? "");
    let firstDirection = $state<ViewSort["direction"]>(initial?.sort[0]?.direction ?? "ascending");
    let secondDirection = $state<ViewSort["direction"]>(initial?.sort[1]?.direction ?? "ascending");
    let thirdDirection = $state<ViewSort["direction"]>(initial?.sort[2]?.direction ?? "ascending");
    let group = $state(initial?.group ?? "");
    let invalid = $state(false);
    let kind = $derived(fields.find(field => field.id === filter)?.kind ?? "text");
    let operators = $derived<ViewOperator[]>(["eq","neq",...(kind === "text" ? ["contains" as const] : []),
        ...(kind === "number" || kind === "date" ? ["lt" as const,"gt" as const] : []),"empty","not-empty"]);
    let operatorLabels = $derived({eq:t("viewEq"),neq:t("viewNeq"),lt:t("viewLt"),gt:t("viewGt"),contains:t("viewContains"),empty:t("viewEmpty"),"not-empty":t("viewNotEmpty")});
    function apply() {
        invalid = false;
        const keys = [first,second,third].filter(Boolean);
        if (new Set(keys).size !== keys.length) { invalid = true; return; }
        let typed: CellValue = null;
        if (filter && operator !== "empty" && operator !== "not-empty") {
            if (kind === "number") typed = value.trim() ? Number(value) : null;
            else if (kind === "checkbox") typed = value === "true" ? true : value === "false" ? false : null;
            else typed = value;
            if (typed === null || !validCellValue(kind,typed) || !operators.includes(operator)) { invalid = true; return; }
        }
        const sort: ViewSort[] = [];
        if (first) sort.push({field:first,direction:firstDirection});
        if (second) sort.push({field:second,direction:secondDirection});
        if (third) sort.push({field:third,direction:thirdDirection});
        onApply({version:1,layout,query:{filter:filter ? {field:filter,operator,value:typed} : undefined,sort,group},columns:[...columnIds],hidden:hidden.filter(id => columnIds.includes(id))});
    }
    function reset() {
        layout = "table"; filter = ""; operator = "eq"; value = ""; first = ""; second = ""; third = ""; group = "";
        firstDirection = "ascending"; secondDirection = "ascending"; thirdDirection = "ascending"; invalid = false;
        ordered = collection.properties.map(p => p.id); hidden = [];
        onApply({version:1,layout:"table",query:{sort:[],group:""},columns:[],hidden:[]});
    }
</script>
<details>
    <summary>{t("viewOptions")}</summary>
    <div class="options">
        <label>{t("viewLayout")}
            <select bind:value={layout} {disabled}>
                {#each collectionLayouts as item (item)}<option value={item}>{layoutLabels[item]}</option>{/each}
            </select>
        </label>
        <label>{t("viewFilter")}
            <select bind:value={filter} {disabled} onchange={() => { operator = "eq"; value = ""; }}>
                <option value="">{t("viewNone")}</option>
                {#each fields as field (field.id)}<option value={field.id}>{field.name}</option>{/each}
            </select>
        </label>
        {#if filter}
            <label>{t("viewOperator")}
                <select bind:value={operator} {disabled}>
                    {#each operators as op (op)}<option value={op}>{operatorLabels[op]}</option>{/each}
                </select>
            </label>
            {#if operator !== "empty" && operator !== "not-empty"}
                <label>{t("cellValue")}
                    {#if kind === "checkbox"}
                        <select bind:value {disabled}><option value="">{t("unset")}</option><option value="true">{t("yes")}</option><option value="false">{t("no")}</option></select>
                    {:else if kind === "date"}
                        <input type="date" bind:value {disabled} />
                    {:else}
                        <Input bind:value {disabled} maxlength={2048} />
                    {/if}
                </label>
            {/if}
        {/if}
        <label>{t("viewSort")}
            <select bind:value={first} {disabled}>
                <option value="">{t("viewNone")}</option>
                {#each fields as field (field.id)}<option value={field.id}>{field.name}</option>{/each}
            </select>
        </label>
        <label>{t("viewSort")}
            <select bind:value={firstDirection} disabled={disabled || !first}>
                <option value="ascending">{t("viewAsc")}</option><option value="descending">{t("viewDesc")}</option>
            </select>
        </label>
        <label>{t("viewSort2")}
            <select bind:value={second} {disabled}>
                <option value="">{t("viewNone")}</option>
                {#each fields as field (field.id)}<option value={field.id}>{field.name}</option>{/each}
            </select>
        </label>
        <label>{t("viewSort2")}
            <select bind:value={secondDirection} disabled={disabled || !second}>
                <option value="ascending">{t("viewAsc")}</option><option value="descending">{t("viewDesc")}</option>
            </select>
        </label>
        <label>{t("viewSort3")}
            <select bind:value={third} {disabled}>
                <option value="">{t("viewNone")}</option>
                {#each fields as field (field.id)}<option value={field.id}>{field.name}</option>{/each}
            </select>
        </label>
        <label>{t("viewSort3")}
            <select bind:value={thirdDirection} disabled={disabled || !third}>
                <option value="ascending">{t("viewAsc")}</option><option value="descending">{t("viewDesc")}</option>
            </select>
        </label>
        <label>{t("viewGroup")}
            <select bind:value={group} {disabled}>
                <option value="">{t("viewNone")}</option>
                {#each fields as field (field.id)}<option value={field.id}>{field.name}</option>{/each}
            </select>
        </label>
        <fieldset class="column-options" {disabled}>
            <legend>{t("viewColumns")}</legend>
            {#each columnIds as id, index (id)}
                <div class="controls">
                    <label class="visibility"><input type="checkbox" checked={!hidden.includes(id)} onchange={() => toggle(id)} />{collection.properties.find(p => p.id === id)?.name}</label>
                    <Button size="sm" variant="ghost" disabled={disabled || index === 0} onclick={() => move(id,-1)} aria-label={t("viewUp")}>{t("viewUp")}</Button>
                    <Button size="sm" variant="ghost" disabled={disabled || index === columnIds.length-1} onclick={() => move(id,1)} aria-label={t("viewDown")}>{t("viewDown")}</Button>
                </div>
            {/each}
        </fieldset>
        <div class="controls">
            <Button size="sm" {disabled} onclick={apply}>{t("viewApply")}</Button>
            <Button size="sm" variant="outline" {disabled} onclick={reset}>{t("viewReset")}</Button>
        </div>
        {#if invalid}<p role="alert">{t("viewInvalid")}</p>{/if}
    </div>
</details>
<style>
    .options { display: flex; flex-wrap: wrap; align-items: end; gap: var(--milo-space-2); padding: var(--milo-space-2); }
    label { display: grid; gap: var(--milo-space-1); min-width: 0; }
    select, input { border: var(--milo-border-width) solid var(--border); background: var(--background); color: var(--foreground); padding: var(--milo-space-2); }
    .controls { display: flex; align-items: center; gap: var(--milo-space-2); }
    .column-options { flex-basis: 100%; }
    .visibility { display: flex; align-items: center; gap: var(--milo-space-2); flex: 1; }
</style>
