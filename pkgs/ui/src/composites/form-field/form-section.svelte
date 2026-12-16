<script lang="ts">
    import type { HTMLFieldsetAttributes } from "svelte/elements";
    let { label, children, ...attributes }: HTMLFieldsetAttributes & { label?: string } = $props();
</script>

<fieldset {...attributes} class={["form-section", attributes.class]}>
    {#if label}<legend>{label}</legend>{/if}
    {@render children?.()}
</fieldset>

<style>
    .form-section { display: grid; gap: var(--milo-space-4); min-inline-size: 0; margin: 0; padding: 0; border: 0; }
    legend { margin-block-end: var(--milo-space-3); font-weight: 600; }
</style>
