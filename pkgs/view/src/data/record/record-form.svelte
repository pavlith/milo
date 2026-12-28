<script lang="ts">
    import { untrack } from "svelte";
    import type { CollectionSchema, JSONValue } from "@milo-platform/data-contract/data";
    import { FormFields, formChanges, formDefaults, formErrors } from "@milo-platform/ui/form-field";
    import { Button } from "@milo-platform/ui/button";
    import FieldEditor from "../fields/field-editor.svelte";
    import { defaultValue } from "../fields/registry";
    import { validateValue } from "../fields/validation";
    import type { FieldResources } from "../fields/types";
    let { schema, patch = false, initial = {}, draft, ondraft, locale = "en", resources, onsubmit, oncancel, ondirty, disabled = false }: {
        schema: CollectionSchema; patch?: boolean; initial?: Record<string, JSONValue>; draft?: Record<string, JSONValue>; ondraft?: (values: Record<string, JSONValue>) => void; locale?: "en" | "ru"; resources?: FieldResources;
        onsubmit: (values: Record<string, JSONValue>) => Promise<void>; oncancel?: () => void; ondirty?: (dirty: boolean) => void; disabled?: boolean;
    } = $props();
    let values = $state<Record<string, JSONValue>>({});
    let baseline = $state.raw<Record<string, JSONValue>>({});
    let fields = $derived(schema.fields.map(field => ({
        ...field, defaultValue: defaultValue(field),
        validate(value: JSONValue) {
            const issue = validateValue(field, value);
            if (!issue) return;
            if (issue === "required") return locale === "ru" ? "Обязательное поле" : "Required field";
            return locale === "ru" ? "Проверьте значение" : "Check the value";
        },
    })));
    let invalidEditors = $state<Record<string, boolean>>({});
    let busy = $state(false);
    let failed = $state(false);
    let attempted = $state(false);
    $effect(() => {
        baseline = formDefaults<JSONValue>(fields, initial);
        values = untrack(() => formDefaults(fields, draft ?? baseline));
        invalidEditors = {}; attempted = false; failed = false;
    });
    let changes = $derived(formChanges(fields, baseline, values));
    let dirty = $derived(Object.keys(changes).length > 0 || Object.values(invalidEditors).some(Boolean));
    let errors = $derived(formErrors(fields, values, locale));
    $effect(() => { const changed = dirty, snapshot = $state.snapshot(values); untrack(() => { ondirty?.(changed); ondraft?.(snapshot); }); });
    export function discard() { values = { ...baseline }; invalidEditors = {}; attempted = false; failed = false; return true; }
    export async function save(): Promise<boolean> {
        attempted = true;
        if (busy || disabled || Object.values(errors).some(Boolean) || Object.values(invalidEditors).some(Boolean)) return false;
        busy = true; failed = false;
        try {
            const snapshot = $state.snapshot(values);
            if (!patch || dirty) await onsubmit(patch ? $state.snapshot(changes) : snapshot);
            else oncancel?.();
            baseline = snapshot;
            return true;
        }
        catch { failed = true; return false; }
        finally { busy = false; }
    }
    function submit(event: SubmitEvent) { event.preventDefault(); void save(); }

</script>
<form onsubmit={submit} aria-busy={busy}>
    <FormFields {fields} {values} disabled={disabled || busy} errors={attempted ? errors : undefined}>
        {#snippet children(field, control)}
            <FieldEditor {...control} {field} value={values[field.id]} {locale} {resources} onchange={value => values[field.id] = value} onvalidity={valid => invalidEditors[field.id] = !valid} />
        {/snippet}
    </FormFields>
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
