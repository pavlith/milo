<script lang="ts">
    import type { Snippet } from "svelte";

    let { label, description, error, disabled, required, horizontal, children }: {
        label: string;
        description?: string;
        error?: string;
        disabled?: boolean;
        required?: boolean;
        horizontal?: boolean;
        children: Snippet<[{
            id: string;
            disabled?: boolean;
            required?: boolean;
            "aria-invalid"?: true;
            "aria-describedby"?: string;
        }]>;
    } = $props();
    const id = $props.id();
    let describedBy = $derived([
        description && id + "-description",
        error && id + "-error",
    ].filter(Boolean).join(" ") || undefined);
</script>

<div data-slot="form-field" class="field" class:horizontal data-invalid={!!error || undefined} data-disabled={disabled || undefined}>
    <label data-slot="form-field-label" for={id}>{label}{#if required}<span aria-hidden="true"> *</span>{/if}</label>
    <div data-slot="form-field-control" class="control">
        {@render children({ id, required, disabled, "aria-invalid": error ? true : undefined, "aria-describedby": describedBy })}
        {#if description}<p data-slot="form-field-description" id={id + "-description"}>{description}</p>{/if}
        {#if error}<p data-slot="form-field-error" class="error" role="alert" id={id + "-error"}>{error}</p>{/if}
    </div>
</div>

<style>
    .field, .control { display: grid; min-inline-size: 0; gap: var(--milo-space-2); }
    .field > label { color: var(--muted-foreground); font-size: var(--milo-font-size); font-weight: 500; }
    .horizontal { display: flex; align-items: baseline; flex-wrap: wrap; column-gap: var(--milo-space-4); }
    .horizontal .control { flex: 1 1 14rem; }
    p { margin: 0; font-size: var(--milo-text-caption); color: var(--muted-foreground); }
    .error { color: var(--destructive); }
    .field[data-disabled] > label { opacity: var(--milo-disabled-opacity); }
    .field[data-invalid] > label { color: var(--destructive); }
</style>
