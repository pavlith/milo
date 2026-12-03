<script lang="ts">
    import { Menubar as MenubarPrimitive } from "bits-ui";
    import MinusIcon from "@lucide/svelte/icons/minus";
    import CheckIcon from "@lucide/svelte/icons/check";
    import { cn, type WithoutChildrenOrChild } from "$lib/components/utils.js";
    import type { Snippet } from "svelte";

    let {
        ref = $bindable(null),
        class: className,
        checked = $bindable(false),
        indeterminate = $bindable(false),
        inset,
        children: childrenProp,
        closeOnSelect = false,
        ...restProps
    }: WithoutChildrenOrChild<MenubarPrimitive.CheckboxItemProps> & {
        inset?: boolean;
        children?: Snippet;
    } = $props();
</script>

<MenubarPrimitive.CheckboxItem
    bind:ref
    {closeOnSelect}
    bind:checked
    bind:indeterminate
    data-slot="menubar-checkbox-item"
    data-inset={inset}
    class={cn("menu-row pl-8", className)}
    {...restProps}
>
    {#snippet children({ checked: checked, indeterminate: indeterminate })}
        <span
            class="pointer-events-none absolute left-2 flex size-4 items-center justify-center [&_svg:not([class*='size-'])]:size-4"
        >
            {#if indeterminate}
                <MinusIcon />
            {:else if checked}
                <CheckIcon />
            {/if}
        </span>
        {@render childrenProp?.()}
    {/snippet}
</MenubarPrimitive.CheckboxItem>
