<script lang="ts">
    import { untrack } from "svelte";
    import type { CollectionSchema, Field, FieldKind, FieldConfig, SchemaMigrationRequest, SchemaMigrationResult } from "@milo-platform/data-contract/data";
    import { Input } from "@milo-platform/ui/input";
    import { Select } from "@milo-platform/ui/select";
    import { Textarea } from "@milo-platform/ui/textarea";
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { Button } from "@milo-platform/ui/button";
    import { FormField, MultiText } from "@milo-platform/ui/form-field";
    import { fieldRegistry } from "../fields/registry";
    let { schema, locale = "en", onsave, onmigrate, oncancel }: { schema: CollectionSchema; locale?: "en" | "ru"; onsave: (fields: Field[]) => Promise<void>; onmigrate?: (request: SchemaMigrationRequest) => Promise<SchemaMigrationResult>; oncancel?: () => void } = $props();
    let fields = $state<Field[]>(untrack(() => structuredClone(schema.fields)));
    let configs = $state<Record<string, string>>(untrack(() => Object.fromEntries(schema.fields.map(f => [f.id, JSON.stringify(f.config ?? {}, null, 2)]))));
    let busy = $state(false), failed = $state(false), preview = $state(false);
    let migration = $state.raw<SchemaMigrationResult>();
    let migrationPlan = $state.raw<SchemaMigrationRequest>();
    let backfill = $state("{}");
    let allowDrops = $state(false), allowConversions = $state(false);
    const configuration = $derived(JSON.stringify([fields, configs, backfill, allowDrops, allowConversions, schema.collection.revision]));
    let reviewed = $state("");
    async function review() {
        reviewed = configuration;
        preview = true; failed = false; migration = undefined; migrationPlan = undefined;
        if (!onmigrate) return;
        busy = true;
        try {
            const next = $state.snapshot(fields).map(f => ({ ...f, config: JSON.parse(configs[f.id] || "{}") as FieldConfig }));
            const plan: SchemaMigrationRequest = { collectionId: schema.collection.id, revision: schema.collection.revision, groupId: schema.groupId, fields: next, backfill: JSON.parse(backfill), convertFields: allowConversions ? next.filter(f => schema.fields.some(p => p.id === f.id && p.kind !== f.kind)).map(f => f.id) : [], dropFields: allowDrops ? schema.fields.filter(f => !next.some(n => n.id === f.id)).map(f => f.id) : [], preview: true };
            migration = await onmigrate(plan); migrationPlan = plan;
        } catch { failed = true; } finally { busy = false; }
    }
    async function applyMigration() {
        if (!onmigrate || !migrationPlan || !migration || reviewed !== configuration || migration.incompatible || busy) return;
        busy = true; failed = false;
        try { await onmigrate({ ...migrationPlan, preview: false }); } catch { failed = true; } finally { busy = false; }
    }
    let dragging = $state<string>();
    const kinds = Object.keys(fieldRegistry) as FieldKind[];
    function add() {
        const id = crypto.randomUUID().replaceAll("-", "");
        fields.push({ id, name: locale === "ru" ? "Новое поле" : "New field", kind: "text", required: false }); configs[id] = "{}";
        preview = false;
    }
    function move(id: string, offset: number) {
        const i = fields.findIndex(f => f.id === id), j = i + offset;
        if (j < 0 || j >= fields.length) return;
        [fields[i], fields[j]] = [fields[j], fields[i]]; preview = false;
    }
    async function save() {
        if (busy) return; busy = true; failed = false;
        try {
            const next = $state.snapshot(fields).map(f => ({ ...f, config: JSON.parse(configs[f.id] || "{}") as FieldConfig }));
            await onsave(next);
        } catch { failed = true; } finally { busy = false; }
    }
    let removed = $derived(schema.fields.filter(f => !fields.some(n => n.id === f.id)));
    let changed = $derived(fields.filter(f => { const before = schema.fields.find(p => p.id === f.id); return before && (before.kind !== f.kind || before.required !== f.required); }));
</script>
<div class="designer">
    <h3>{locale === "ru" ? "Схема коллекции" : "Collection schema"}</h3>
    {#each fields as field, i (field.id)}
        <!-- svelte-ignore a11y_no_static_element_interactions (drop target; keyboard move buttons provided) -->
        <section draggable={!busy} ondragstart={event => { if (event.target === event.currentTarget) { dragging = field.id; event.dataTransfer?.setData("text/plain", field.id); } }} ondragend={() => dragging = undefined} ondragover={event => { if (dragging) event.preventDefault(); }} ondrop={event => { event.preventDefault(); if (!dragging || dragging === field.id) return; const from = fields.findIndex(f => f.id === dragging); const [item] = fields.splice(from, 1); fields.splice(i, 0, item); dragging = undefined; preview = false; }}>
            <div class="row">
                <Input aria-label={locale === "ru" ? "Имя поля" : "Field name"} bind:value={field.name} disabled={busy} />
                <Select aria-label={locale === "ru" ? "Тип поля" : "Field type"} value={field.kind} disabled={busy} onchange={event => {
                    field.kind = event.currentTarget.value as FieldKind;
                    if (field.kind !== "select" && field.kind !== "multiselect") field.options = undefined;
                }}>
                    {#each kinds as kind}<option value={kind}>{fieldRegistry[kind].title[locale]}</option>{/each}
                </Select>
                <label><Checkbox bind:checked={field.required} disabled={busy} />{locale === "ru" ? "Обязательное" : "Required"}</label>
                <Button variant="ghost" size="xs" disabled={busy || i === 0} onclick={() => move(field.id, -1)} aria-label={locale === "ru" ? "Выше" : "Move up"}>↑</Button>
                <Button variant="ghost" size="xs" disabled={busy || i === fields.length - 1} onclick={() => move(field.id, 1)} aria-label={locale === "ru" ? "Ниже" : "Move down"}>↓</Button>
                <Button variant="ghost" size="xs" disabled={busy} onclick={() => { fields = fields.filter(f => f.id !== field.id); preview = false; }}>{locale === "ru" ? "Удалить" : "Remove"}</Button>
            </div>
            {#if field.kind === "select" || field.kind === "multiselect"}
                {@const label = locale === "ru" ? "ID вариантов" : "Option IDs"}
                <FormField {label}>
                    {#snippet children(control)}
                        <MultiText {label} {locale} id={control.id} disabled={busy} values={field.options ?? []} onchange={values => field.options = values}/>
                    {/snippet}
                </FormField>
            {/if}
            <small>{field.id}</small>
            <details><summary>{locale === "ru" ? "Настройки: подписи, валюта, ссылки, значение по умолчанию" : "Configuration: labels, currency, references, default"}</summary>
                <Textarea aria-label={locale === "ru" ? "Настройки JSON" : "JSON configuration"} bind:value={configs[field.id]} disabled={busy} />
                <code>{'{"optionLabels":{"id":"Label"},"currency":"RUB","precision":2,"allowedOwners":["milo.data"],"allowedTypes":["record"],"default":null}'}</code>
            </details>
        </section>
    {/each}
    <div class="row">
        <Button variant="outline" disabled={busy || fields.length >= 128} onclick={add}>{locale === "ru" ? "Добавить поле" : "Add field"}</Button>
        <Button disabled={busy} onclick={() => void review()}>{locale === "ru" ? "Проверить изменения" : "Review changes"}</Button>
        {#if oncancel}<Button variant="ghost" disabled={busy} onclick={oncancel}>{locale === "ru" ? "Отмена" : "Cancel"}</Button>{/if}
    </div>
    {#if preview}
        <aside>
            <p>{locale === "ru" ? "Добавлено / изменено / удалено" : "Added / changed / removed"}: {fields.filter(f => !schema.fields.some(p => p.id === f.id)).length} / {changed.length} / {removed.length}</p>
            {#each removed as field}<p>− {field.name}</p>{/each}
            {#each changed as field}<p>↻ {field.name}: {field.kind}</p>{/each}
            <p>{locale === "ru" ? "Заполненные поля защищены: удаление, смена типа и обязательность без заполнения будут отклонены сервером." : "Populated fields are protected: removal, type changes and required fields without a backfill are rejected by the server."}</p>
            {#if onmigrate}
                <label><Checkbox bind:checked={allowConversions} onchange={() => migration = undefined} />{locale === "ru" ? "Явно преобразовать изменённые типы" : "Explicitly convert changed types"}</label>
                <label><Checkbox bind:checked={allowDrops} onchange={() => migration = undefined} />{locale === "ru" ? "Разрешить удаление значений удалённых полей" : "Allow discarding values of removed fields"}</label>
                <Textarea aria-label={locale === "ru" ? "Заполнение по ID поля (JSON)" : "Backfill by field ID (JSON)"} bind:value={backfill} onchange={() => migration = undefined} />
                <Button variant="outline" disabled={busy} onclick={() => void review()}>{locale === "ru" ? "Рассчитать миграцию" : "Preview migration"}</Button>
                {#if migration && reviewed === configuration}
                    <p>{locale === "ru" ? "Записей / несовместимых значений" : "Records / incompatible values"}: {migration.records} / {migration.incompatible}</p>
                    <p>{locale === "ru" ? "Связи / представления / индексы" : "Incoming links / views / indexes"}: {migration.dependencies.incomingRelations} / {migration.dependencies.views} / {migration.dependencies.indexes}</p>
                    {#each migration.issues as issue}<p>{issue.recordId} · {issue.fieldId} · {issue.reason}</p>{/each}
                    <p>{locale === "ru" ? "Будет применён только рассчитанный выше план." : "Only the plan previewed above will be applied."}</p>
                    <Button disabled={busy || migration.incompatible > 0} onclick={() => void applyMigration()}>{locale === "ru" ? "Подтвердить миграцию" : "Confirm migration"}</Button>
                {/if}
            {:else}<Button disabled={busy || reviewed !== configuration} onclick={() => void save()}>{locale === "ru" ? "Применить изменения" : "Apply changes"}</Button>{/if}
        </aside>
    {/if}
    {#if failed}<p role="alert">{locale === "ru" ? "Схема не сохранена. Проверьте значения, зависимости и ревизию. Заполненные поля требуют явной миграции." : "Schema was not saved. Check values, dependencies and revision. Populated fields require an explicit migration."}</p>{/if}
</div>
<style>
    .designer { display: grid; gap: var(--milo-space-4); min-inline-size: 0; }
    section, aside { display: grid; gap: var(--milo-space-3); padding: var(--milo-space-3); border: 1px solid var(--border); border-radius: var(--radius); }
    .row { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-2); }
    .row :global(input:not([type=checkbox])), .row :global(select) { flex: 1; min-inline-size: 8rem; }
    label { display: inline-flex; gap: var(--milo-space-2); align-items: center; }
    code { display: block; overflow-wrap: anywhere; font-size: var(--milo-text-caption); }
    p[role=alert] { color: var(--destructive); }
</style>
