<script lang="ts">
    import type { HTMLTextareaAttributes } from "svelte/elements";
    import type { WithElementRef } from "../../internal/utils.js";

    let {
        ref = $bindable(null),
        value = $bindable(),
        class: className,
        ...attributes
    }: WithElementRef<HTMLTextareaAttributes, HTMLTextAreaElement> = $props();
</script>

<textarea bind:this={ref} bind:value data-slot="textarea" class={["milo-ui-field", className]} {...attributes}></textarea>
