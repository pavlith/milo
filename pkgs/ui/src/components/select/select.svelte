<script lang="ts" generics="T">
    import type { HTMLSelectAttributes } from "svelte/elements";
    import type { WithElementRef } from "../../internal/utils.js";

    type Props = WithElementRef<Omit<HTMLSelectAttributes, "value">, HTMLSelectElement> & { value?: T };

    let {
        ref = $bindable(null),
        value = $bindable(),
        class: className,
        children,
        ...attributes
    }: Props = $props();
</script>

<select bind:this={ref} bind:value data-slot="select" class={["milo-ui-field", className]} {...attributes}>
    {@render children?.()}
</select>
