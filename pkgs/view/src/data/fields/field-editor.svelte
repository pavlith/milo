<script lang="ts">
    import { untrack } from "svelte";
    import type { Field, JSONValue } from "@milo-platform/data-contract/data";
    import type { FormControl } from "@milo-platform/ui/form-field";
    import { Input } from "@milo-platform/ui/input";
    import { Textarea } from "@milo-platform/ui/textarea";
    import { Select } from "@milo-platform/ui/select";
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { Button } from "@milo-platform/ui/button";
    import { ResourcePicker } from "../../resources/index";
    import FieldValue from "./field-value.svelte";
    import { allowsResource } from "./validation";
    import { fieldRegistry } from "./registry";
    import type { FieldResources } from "./types";
    let { field, value, onchange, id, disabled = false, required, "aria-invalid": issue, "aria-describedby": describedBy, locale = "en", resources, onvalidity }: Partial<FormControl> & {
        field: Field; value?: JSONValue; onchange: (value: JSONValue) => void; locale?: "en" | "ru"; resources?: FieldResources; onvalidity?: (valid: boolean) => void;
    } = $props();
    const attributes = $derived({ id, disabled, "aria-required": required, "aria-invalid": issue, "aria-describedby": describedBy });
    let editor = $derived(fieldRegistry[field.kind].editor);
    let draft = $state("");
    let invalid = $state(false);
    let picking = $state(false);
    $effect(() => {
        const v = value;
        draft = editor === "json" || editor === "references" ? (v == null ? "" : JSON.stringify(v, null, 2)) : v == null ? "" : String(v);
        invalid = false;
        untrack(() => onvalidity?.(true));
    });
    function change(raw: string) {
        draft = raw;
        let next: JSONValue = raw;
        try {
            if (editor === "json" || editor === "references") next = raw === "" ? null : JSON.parse(raw);
            else if (editor === "number") { next = raw === "" ? null : Number(raw); if (typeof next === "number" && !Number.isFinite(next)) throw Error(); }
            else if (editor === "datetime") next = raw === "" ? null : new Date(raw + "Z").toISOString();
            else if (editor === "date" || editor === "select" || editor === "reference" || editor === "color") next = raw === "" ? null : raw;
            invalid = false; onvalidity?.(true); onchange(next);
        } catch { invalid = true; onvalidity?.(false); }
    }
    async function discover(signal: AbortSignal) {
        const providers = await resources?.picker.discover?.(signal) ?? [];
        const describe = resources?.providerType;
        return describe ? providers.filter(provider => allowsResource(field, describe(provider.value))) : providers;
    }
    let dateTime = $derived(typeof value === "string" && !Number.isNaN(Date.parse(value)) ? new Date(value).toISOString().slice(0, 19) : "");
</script>
<div class="editor">
{#if editor === "checkbox"}
    <Checkbox {...attributes} checked={value === true} onchange={event => onchange(event.currentTarget.checked)} />
{:else if editor === "select" || editor === "multiselect"}
    <Select {...attributes} multiple={editor === "multiselect"} value={value ?? (editor === "multiselect" ? [] : "")} onchange={event => onchange(editor === "multiselect" ? Array.from(event.currentTarget.selectedOptions, o => o.value) : event.currentTarget.value || null)}>
        {#if editor === "select"}<option value="">—</option>{/if}
        {#each field.options ?? [] as option (option)}<option value={option}>{field.config?.optionLabels?.[option] ?? option}</option>{/each}
    </Select>
{:else if editor === "textarea" || editor === "json" || editor === "references"}
    <Textarea {...attributes} value={draft} aria-invalid={invalid || issue} onchange={event => change(event.currentTarget.value)} />
{:else if editor === "datetime"}
    <Input {...attributes} type="datetime-local" step="1" value={dateTime} oninput={event => change(event.currentTarget.value)} />
    <small>UTC</small>
{:else}
    <Input {...attributes} type={editor === "number" ? "number" : editor === "date" ? "date" : editor === "color" ? "color" : field.kind === "email" ? "email" : field.kind === "phone" ? "tel" : "text"} step={field.kind === "currency" ? "1" : "any"} value={editor === "color" && value == null ? "#000000" : draft} oninput={event => change(event.currentTarget.value)} />
{/if}
{#if (editor === "reference" || editor === "references") && resources}
    {#if editor === "references" && Array.isArray(value)}
        {#each value as address, index}
            <FieldValue {field} value={[address]} {locale} {resources}/>
            <Button type="button" variant="ghost" size="xs" {disabled} onclick={() => {
                if (Array.isArray(value)) onchange(value.filter((_, i) => i !== index));
            }}>{locale === "ru" ? "Убрать ссылку" : "Remove link"}</Button>
        {/each}
    {:else}
        <FieldValue {field} {value} {locale} {resources} />
    {/if}
    <Button type="button" variant="outline" size="sm" {disabled} onclick={() => picking = !picking}>{locale === "ru" ? "Выбрать ресурс" : "Choose resource"}</Button>
    {#if picking}
        <ResourcePicker {...resources.picker} {discover} {disabled} onCancel={() => picking = false} onPick={({ provider, item }) => {
            const address = resources.address(provider, item.id);
            onchange(editor === "references" ? [...new Set([...(Array.isArray(value) ? value : []), address])] : address);
            picking = false;
        }} />
    {/if}
{/if}
{#if !field.required && value != null}
    <Button type="button" variant="ghost" size="xs" {disabled} onclick={() => { invalid = false; onvalidity?.(true); onchange(null); }}>{locale === "ru" ? "Очистить" : "Clear"}</Button>
{/if}
{#if invalid}<small role="alert">{locale === "ru" ? "Неверное значение" : "Invalid value"}</small>{/if}
</div>
<style>
    .editor { display: grid; min-inline-size: 0; gap: var(--milo-space-2); }
    small { color: var(--muted-foreground); }
    small[role=alert] { color: var(--destructive); }
</style>
