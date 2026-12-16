<script lang="ts">
    import Button from "../../components/button/button.svelte";
    import type { HTMLButtonAttributes } from "svelte/elements";

    let { label, iconOnly = false, children, ...attributes }: HTMLButtonAttributes & {
        label: string;
        iconOnly?: boolean;
    } = $props();
</script>

<Button
    {...attributes}
    variant={iconOnly ? "ghost" : "outline"}
    size={iconOnly ? "icon-xs" : "xs"}
    aria-label={attributes["aria-label"] ?? label}
    title={attributes.title ?? label}
>
    {@render children?.()}
    {#if !iconOnly}{label}{/if}
</Button>
