<script lang="ts" generics="V, F extends FormItem<V>">
    import type { Snippet } from "svelte";
    import FormField from "./form-field.svelte";
    import { activeFields, fieldDisabled, type FormControl, type FormItem, type FormValues } from "./form";
    let { fields, values, disabled, loading, saving, errors, children: editor }: {
        fields: readonly F[];
        values: FormValues<V>;
        loading?: boolean;
        saving?: boolean;
        disabled?: boolean;
        errors?: Record<string, string | undefined>;
        children: Snippet<[F, FormControl]>;
    } = $props();
</script>

{#each activeFields(fields, values) as item (item.id)}
    <FormField fieldID={item.id} label={item.name} description={item.description} hint={item.hint} required={item.required} disabled={disabled || loading || saving || fieldDisabled(item, values)} error={errors?.[item.id]}>
        {#snippet children(control)}
            {@render editor(item, control)}
        {/snippet}
    </FormField>
{/each}
