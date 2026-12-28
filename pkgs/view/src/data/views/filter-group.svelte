<script lang="ts">
    import type { Field, Filter, JSONValue } from "@milo-platform/data-contract/data";
    import { Button } from "@milo-platform/ui/button";
    import { Select } from "@milo-platform/ui/select";
    import FieldEditor from "../fields/field-editor.svelte";
    import { fieldRegistry } from "../fields/registry";
    import type { FieldResources } from "../fields/types";
    import FilterGroup from "./filter-group.svelte";

    let { fields, value, change, resources, locale, depth = 0 }: {
        fields: Field[];
        value?: Filter;
        change: (next?: Filter) => void;
        resources?: FieldResources;
        locale: "ru" | "en";
        depth?: number;
    } = $props();

    const comparisons = {
        eq: ["Equals", "Равно"], ne: ["Does not equal", "Не равно"],
        lt: ["Less than", "Меньше"], lte: ["At most", "Не больше"],
        gt: ["Greater than", "Больше"], gte: ["At least", "Не меньше"],
        between: ["Between", "Между"], in: ["Is one of", "Входит в список"],
        notIn: ["Is none of", "Не входит в список"], isNull: ["Is empty", "Пусто"],
        isNotNull: ["Is set", "Заполнено"], contains: ["Contains", "Содержит"],
        notContains: ["Does not contain", "Не содержит"],
        startsWith: ["Starts with", "Начинается с"], endsWith: ["Ends with", "Заканчивается на"],
        has: ["Includes", "Включает"], hasAny: ["Includes any", "Включает любое"],
        hasAll: ["Includes all", "Включает все"],
        not: ["Exclude matching conditions", "Исключить совпадения"],
        and: ["All conditions", "Все условия"], or: ["Any condition", "Любое условие"],
    } satisfies Record<Filter["op"], [string, string]>;

    let fieldId = $state("");
    let op = $state<Filter["op"]>("isNotNull");
    let operands = $state<JSONValue[]>([null]);
    let invalid = $state<boolean[]>([false]);
    let ru = $derived(locale === "ru");
    let selected = $derived(fields.find(f => f.id === fieldId));
    let field = $derived.by(() => {
        if (!selected) return undefined;
        if (["contains", "notContains", "startsWith", "endsWith"].includes(op)) {
            return { ...selected, kind: "text" as const, required: false };
        }
        if (!["has", "hasAny", "hasAll"].includes(op)) return selected;
        const kind = selected.kind === "multiselect" ? "select" : selected.kind === "multifile" ? "file" : "reference";
        return { ...selected, kind } satisfies Field;
    });
    let unary = $derived(op === "isNull" || op === "isNotNull");
    let multiple = $derived(["in", "notIn", "hasAny", "hasAll"].includes(op));
    let ready = $derived(!!field && (unary || operands.every((item, index) =>
        item != null && !invalid[index] && (field?.kind !== "text" || item !== ""))));
    let grouped = $derived(value?.op === "and" || value?.op === "or" || value?.op === "not");
    let children = $derived(grouped ? value?.children ?? [] : value ? [value] : []);
    let join = $derived(grouped ? value!.op : "and");

    function selectOperator(next: Filter["op"]) {
        op = next;
        operands = next === "between" ? [null, null] : [null];
        invalid = operands.map(() => false);
    }

    function replace(items: Filter[]) {
        if (items.length === 0) change(undefined);
        else if (items.length === 1 && depth === 0 && !grouped) change(items[0]);
        else change({ op: join, children: items });
    }

    function append(group: boolean) {
        if (!ready) return;
        const clause: Filter = { fieldId, op };
        if (!unary) clause.value = multiple || op === "between" ? [...operands] : operands[0];
        const next: Filter = group ? { op: "and", children: [clause] } : clause;
        if (value?.op === "not") change({ op: "and", children: [value, next] });
        else replace([...children, next]);
        fieldId = "";
        selectOperator("isNotNull");
    }
</script>

<div class="group">
    {#if children.length > 1 || grouped}
        <Select aria-label={ru ? "Условия" : "Conditions"} value={join}
            onchange={event => change({ op: event.currentTarget.value as Filter["op"], children })}>
            <option value="and">{comparisons.and[ru ? 1 : 0]}</option>
            <option value="or">{comparisons.or[ru ? 1 : 0]}</option>
            {#if children.length === 1}<option value="not">{comparisons.not[ru ? 1 : 0]}</option>{/if}
        </Select>
    {/if}
    {#each children as child, index}
        <div class="row">
            {#if child.op === "and" || child.op === "or" || child.op === "not"}
                <FilterGroup {fields} {locale} {resources} depth={depth + 1} value={child}
                    change={next => replace(children.flatMap((item, i) => i !== index ? [item] : next ? [next] : []))} />
            {:else}
                <span>{fields.find(f => f.id === child.fieldId)?.name ?? child.fieldId} {comparisons[child.op][ru ? 1 : 0]}
                    {child.value === undefined ? "" : String(child.value)}</span>
            {/if}
            <Button size="xs" variant="ghost" onclick={() => replace(children.filter((_, i) => i !== index))}>
                {ru ? "Удалить" : "Remove"}
            </Button>
        </div>
    {/each}
    <div class="row">
        <Select aria-label={ru ? "Поле" : "Field"} value={fieldId} onchange={event => {
            fieldId = event.currentTarget.value;
            selectOperator("isNotNull");
        }}>
            <option value="">{ru ? "Выбрать поле" : "Choose field"}</option>
            {#each fields as f}<option value={f.id}>{f.name}</option>{/each}
        </Select>
        {#if selected && field}
            <Select aria-label={ru ? "Сравнение" : "Comparison"} value={op}
                onchange={event => selectOperator(event.currentTarget.value as Filter["op"])}>
                {#each fieldRegistry[selected.kind].operators as operator}
                    <option value={operator}>{comparisons[operator as Filter["op"]][ru ? 1 : 0]}</option>
                {/each}
            </Select>
            {#if !unary}
                {#key fieldId + op}
                    {#each operands as operand, index}
                        <FieldEditor {field} {locale} {resources} value={operand}
                            onchange={v => operands[index] = v} onvalidity={v => invalid[index] = !v} />
                    {/each}
                    {#if multiple && operands.length < 64}
                        <Button size="xs" variant="outline" onclick={() => { operands.push(null); invalid.push(false); }}>
                            {ru ? "Добавить значение" : "Add value"}
                        </Button>
                    {/if}
                {/key}
            {/if}
            <Button size="sm" disabled={!ready} onclick={() => append(false)}>
                {ru ? "Добавить условие" : "Add condition"}
            </Button>
            {#if depth < 6}
                <Button size="sm" variant="outline" disabled={!ready} onclick={() => append(true)}>
                    {ru ? "Начать группу" : "Start group"}
                </Button>
            {/if}
        {/if}
    </div>
</div>

<style>
    .group { display: grid; gap: .5rem; min-width: 0; padding-inline-start: .75rem; border-inline-start: 1px solid var(--border); }
    .row { display: flex; flex-wrap: wrap; align-items: center; gap: .5rem; overflow-wrap: anywhere; }
    .row > :global(select) { width: auto; max-width: 100%; }
</style>
