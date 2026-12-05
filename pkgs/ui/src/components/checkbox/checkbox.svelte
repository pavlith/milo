<script lang="ts">
    import type { HTMLInputAttributes } from "svelte/elements";
    import type { WithElementRef } from "../../internal/utils.js";

    let {
        ref = $bindable(null),
        checked = $bindable(),
        indeterminate = $bindable(),
        class: className,
        ...attributes
    }: WithElementRef<Omit<HTMLInputAttributes, "type" | "children">, HTMLInputElement> = $props();
</script>

<input bind:this={ref} type="checkbox" bind:checked bind:indeterminate data-slot="checkbox" class={["milo-ui-checkbox", className]} {...attributes} />
