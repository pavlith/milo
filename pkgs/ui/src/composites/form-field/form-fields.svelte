<script lang="ts" generics="V, F extends FormItem<V>">
    import type { Snippet } from "svelte";
    import FormField from "./form-field.svelte";
    import { activeFields, type FormItem, type FormValues } from "./form";
    let { fields, values, disabled, errors, children: editor }: {
        fields: readonly F[];
        values: FormValues<V>;
        disabled?: boolean;
        errors?: Record<string, string | undefined>;
        children: Snippet<[F, { id: string; disabled?: boolean; required?: boolean; "aria-invalid"?: true; "aria-describedby"?: string }]>;
    } = $props();
</script>

{#each activeFields(fields, values) as item (item.id)}
    <FormField label={item.name} required={item.required} disabled={disabled || item.disabled} error={errors?.[item.id]}>
        {#snippet children(control)}
            {@render editor(item, control)}
        {/snippet}
    </FormField>
{/each}
