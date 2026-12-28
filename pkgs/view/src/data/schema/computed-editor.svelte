<script lang="ts">
    import type { Collection, CollectionSchema, ComputedSpec, DataStoreClient } from "@milo-platform/data-contract/data";
    import { FormFields, formErrors, type FormItem } from "@milo-platform/ui/form-field";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { Select } from "@milo-platform/ui/select";

    let { schema, client, locale, disabled, append }: {
        schema: CollectionSchema; client: DataStoreClient; locale: "en" | "ru";
        disabled: boolean; append: (spec: ComputedSpec) => boolean;
    } = $props();
    let values = $state<Record<string,string>>({ kind: "formula", direction: "incoming", formula: "add", aggregate: "count" });
    let sources = $state.raw<Collection[]>([]);
    let source = $state.raw<CollectionSchema>();
    let failed = $state(false), attempted = $state(false);
    const ru = $derived(locale === "ru");
    const rollup = (v: Readonly<Record<string,string>>) => v.kind === "rollup";
    const formula = (v: Readonly<Record<string,string>>) => !rollup(v);
    const unary = $derived(["upper","lower","trim","length","negate","year","month","day","not","isNull"].includes(values.formula));
    $effect(() => {
        if (!rollup(values)) return;
        const task = new AbortController();
        const id = values.source;
        source = undefined;
        failed = false;
        void (async () => {
            try {
                if (id) {
                    const next = await client.getSchema(id, task.signal);
                    task.signal.throwIfAborted();
                    source = next;
                } else {
                    const list: Collection[] = [];
                    let after: string | undefined;
                    do {
                        const page = await client.listCollections({ after, limit: 100 }, task.signal);
                        task.signal.throwIfAborted();
                        list.push(...page.items.filter(c => !c.archived));
                        after = page.next;
                    } while (after);
                    sources = list;
                }
            } catch { if (!task.signal.aborted) failed = true; }
        })();
        return () => task.abort();
    });
    type Option = { id: string; name: string };
    function item(id: string, name: string, options?: Option[], visible?: FormItem<string>["visible"]) {
        return { id, name, options, visible, defaultValue: "", required: true,
            validate: (v: string) => v?.trim() && (!options || options.some(o => o.id === v)) ? undefined : (ru ? "Проверьте значение" : "Check the value") };
    }
    const ops = (names: string[]) => names.map(id => ({ id, name: id }));
    const relations = $derived((values.direction === "outgoing" ? schema : source)?.fields.filter(f => f.kind === "reference" || f.kind === "multireference") ?? []);
    const fields = $derived([
        item("name", ru ? "Название" : "Name"),
        item("kind", ru ? "Тип" : "Type", [{id:"formula",name:ru?"Формула":"Formula"},{id:"rollup",name:ru?"Агрегация":"Rollup"}]),
        item("formula", ru ? "Функция" : "Function", ops(["add","subtract","multiply","divide","mod","eq","ne","lt","lte","gt","gte","contains","concat","coalesce","upper","lower","trim","length","negate","year","month","day","not","isNull"]), formula),
        item("left", ru ? "Поле" : "Field", schema.fields, formula),
        item("right", ru ? "Второе поле" : "Second field", schema.fields, v => formula(v) && !unary),
        item("source", ru ? "Коллекция" : "Collection", sources, rollup),
        item("direction", ru ? "Направление" : "Direction", [{id:"incoming",name:ru?"Входящие":"Incoming"},{id:"outgoing",name:ru?"Исходящие":"Outgoing"}], rollup),
        item("relation", ru ? "Связь" : "Relation", relations, rollup),
        item("aggregate", ru ? "Агрегация" : "Aggregate", ops(["count","sum","avg","min","max","count_true","percent_true","count_unique"]), rollup),
        item("value", ru ? "Значение" : "Value", (source?.fields ?? []).filter(f => values.aggregate === "count_unique" || f.kind === (values.aggregate.endsWith("_true") ? "checkbox" : "number")), v => rollup(v) && v.aggregate !== "count"),
    ]);
    const errors = $derived(formErrors(fields, values));
    function add() {
        attempted = true;
        if (Object.values(errors).some(Boolean) || (rollup(values) && !source)) return;
        const base = { id: crypto.randomUUID().replaceAll("-", ""), name: values.name.trim() };
        const spec: ComputedSpec = rollup(values) ? {
            ...base, kind: "rollup", direction: values.direction === "incoming" ? "incoming" : "outgoing",
            operation: values.aggregate, sourceCollection: values.source, relationField: values.relation,
            valueField: values.aggregate === "count" ? undefined : values.value,
        } : {
            ...base, kind: "formula", expression: { op: values.formula,
                args: (unary ? [values.left] : [values.left, values.right]).map(fieldId => ({ op: "field", fieldId })) },
        };
        failed = !append(spec);
        if (!failed) { values.name = ""; attempted = false; }
    }
</script>

<details>
    <summary>{ru ? "Добавить вычисляемое поле" : "Add computed field"}</summary>
    <FormFields {fields} {values} {disabled} errors={attempted ? errors : undefined}>
        {#snippet children(field, control)}
            {#if field.options}
                <Select {...control} bind:value={values[field.id]}>
                    <option value="">—</option>
                    {#each field.options as option}<option value={option.id}>{option.name}</option>{/each}
                </Select>
            {:else}
                <Input {...control} bind:value={values[field.id]}/>
            {/if}
        {/snippet}
    </FormFields>
    {#if failed}<p role="alert">{ru ? "Проверьте коллекцию и JSON" : "Check the collection and JSON"}</p>{/if}
    <Button {disabled} onclick={add}>{ru ? "Добавить в черновик" : "Add to draft"}</Button>
</details>
