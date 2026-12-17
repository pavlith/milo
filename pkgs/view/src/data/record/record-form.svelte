<script lang="ts">
    import { untrack } from "svelte";
    import type { CollectionSchema, JSONValue } from "@milo-platform/data-contract/data";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Button } from "@milo-platform/ui/button";
    import FieldEditor from "../fields/field-editor.svelte";
    import { defaultValue } from "../fields/registry";
    import { validateValue } from "../fields/validation";
    import type { FieldResources } from "../fields/types";
    let { schema, initial = {}, draft, ondraft, locale = "en", resources, onsubmit, oncancel, ondirty, disabled = false }: {
        schema: CollectionSchema; initial?: Record<string, JSONValue>; draft?: Record<string, JSONValue>; ondraft?: (values: Record<string, JSONValue>) => void; locale?: "en" | "ru"; resources?: FieldResources;
        onsubmit: (values: Record<string, JSONValue>) => Promise<void>; oncancel?: () => void; ondirty?: (dirty: boolean) => void; disabled?: boolean;
    } = $props();
    let values = $state<Record<string, JSONValue>>({});
    let baseline = $state("");
    let invalidEditors = $state<Record<string, boolean>>({});
    let busy = $state(false);
    let failed = $state(false);
    let attempted = $state(false);
    $effect(() => {
        const source = initial, fields = schema.fields;
        const original = Object.fromEntries(fields.map(field => [field.id, Object.hasOwn(source,field.id) ? source[field.id] : defaultValue(field)]));
        baseline = JSON.stringify(original);
        values = untrack(() => draft ? structuredClone(draft) : original); invalidEditors = {}; attempted = false; failed = false;
    });
    let dirty = $derived(JSON.stringify(values) !== baseline);
    let errors = $derived(Object.fromEntries(schema.fields.map(field => [field.id, validateValue(field, values[field.id])])));
    $effect(() => { const changed = dirty, snapshot = $state.snapshot(values); untrack(() => { ondirty?.(changed); ondraft?.(snapshot); }); });
    export function discard() { values = JSON.parse(baseline); attempted = false; failed = false; return true; }
    export async function save(): Promise<boolean> {
        attempted = true;
        if (busy || disabled || Object.values(errors).some(Boolean) || Object.values(invalidEditors).some(Boolean)) return false;
        busy = true; failed = false;
        try { await onsubmit($state.snapshot(values)); baseline = JSON.stringify(values); return true; }
        catch { failed = true; return false; }
        finally { busy = false; }
    }
    function submit(event: SubmitEvent) { event.preventDefault(); void save(); }

</script>
<form onsubmit={submit} aria-busy={busy}>
    {#each schema.fields as field (field.id)}
        {@const issue = attempted ? errors[field.id] : undefined}
        <FormField label={field.name} required={field.required} disabled={disabled || busy} error={issue ? (locale === "ru" ? (issue === "required" ? "Обязательное поле" : "Проверьте значение") : (issue === "required" ? "Required field" : "Check the value")) : undefined}>
            {#snippet children(control)}
                <FieldEditor {...control} {field} value={values[field.id]} {locale} {resources} onchange={value => values[field.id] = value} onvalidity={valid => invalidEditors[field.id] = !valid} />
            {/snippet}
        </FormField>
    {/each}
    {#if failed}<p role="alert">{locale === "ru" ? "Не удалось сохранить. Обновите запись и повторите попытку." : "Could not save. Reload the record and try again."}</p>{/if}
    <div class="actions">
        <Button type="submit" disabled={disabled || busy}>{busy ? (locale === "ru" ? "Сохранение…" : "Saving…") : (locale === "ru" ? "Сохранить" : "Save")}{dirty ? " *" : ""}</Button>
        {#if oncancel}<Button type="button" variant="outline" disabled={busy} onclick={oncancel}>{locale === "ru" ? "Отмена" : "Cancel"}</Button>{/if}
    </div>
</form>
<style>
    form { display: grid; min-inline-size: 0; gap: var(--milo-space-4); }
    .actions { display: flex; gap: var(--milo-space-2); }
    p[role=alert] { color: var(--destructive); }
</style>
