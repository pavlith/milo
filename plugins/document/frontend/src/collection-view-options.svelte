<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { validCellValue, type Collection, type RecordView, type ViewOperator, type ViewSort, type CellValue, type PropertyKind } from "./collections";
    import { translator, type Locale } from "./i18n";
    import { untrack } from "svelte";
    let { collection, locale, disabled, view, onApply }: {
        collection: Collection; locale: Locale; disabled: boolean; view?: RecordView;
        onApply: (value: RecordView | undefined) => void;
    } = $props();
    let t = $derived(translator(locale));
    const initial = untrack(() => view);
    let fields = $derived([{id:"title",name:t("recordTitle"),kind:"text" as PropertyKind},...collection.properties]);
    let filter = $state(initial?.filter?.field ?? "");
    let operator = $state<ViewOperator>(initial?.filter?.operator ?? "eq");
    let value = $state(initial?.filter?.value == null ? "" : String(initial.filter.value));
    let first = $state(initial?.sort[0]?.field ?? "");
    let second = $state(initial?.sort[1]?.field ?? "");
    let firstDirection = $state<ViewSort["direction"]>(initial?.sort[0]?.direction ?? "ascending");
    let secondDirection = $state<ViewSort["direction"]>(initial?.sort[1]?.direction ?? "ascending");
    let group = $state(initial?.group ?? "");
    let invalid = $state(false);
    let kind = $derived(fields.find(field => field.id === filter)?.kind ?? "text");
    let operators = $derived<ViewOperator[]>(["eq","neq",...(kind === "text" ? ["contains" as const] : []),
        ...(kind === "number" || kind === "date" ? ["lt" as const,"gt" as const] : []),"empty","not-empty"]);
    let operatorLabels = $derived({eq:t("viewEq"),neq:t("viewNeq"),lt:t("viewLt"),gt:t("viewGt"),contains:t("viewContains"),empty:t("viewEmpty"),"not-empty":t("viewNotEmpty")});
    function apply() {
        invalid = false;
        if (first && second === first) { invalid = true; return; }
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
        onApply(filter || sort.length || group ? {filter:filter ? {field:filter,operator,value:typed} : undefined,sort,group} : undefined);
    }
    function reset() {
        filter = ""; operator = "eq"; value = ""; first = ""; second = ""; group = "";
        firstDirection = "ascending"; secondDirection = "ascending"; invalid = false;
        onApply(undefined);
    }
</script>
<details>
    <summary>{t("viewOptions")}</summary>
    <div class="options">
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
        <label>{t("viewGroup")}
            <select bind:value={group} {disabled}>
                <option value="">{t("viewNone")}</option>
                {#each fields as field (field.id)}<option value={field.id}>{field.name}</option>{/each}
            </select>
        </label>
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
    .controls { display: flex; gap: var(--milo-space-2); }
</style>
