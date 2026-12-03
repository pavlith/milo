<script lang="ts">
    import { Popover as PopoverPrimitive } from "bits-ui";
    import { cn, type WithoutChildrenOrChild } from "$lib/components/utils.js";
    import PopoverPortal from "./popover-portal.svelte";
    import type { ComponentProps } from "svelte";

    let {
        ref = $bindable(null),
        class: className,
        sideOffset = 4,
        align = "center",
        portalProps,
        ...restProps
    }: PopoverPrimitive.ContentProps & {
        portalProps?: WithoutChildrenOrChild<ComponentProps<typeof PopoverPortal>>;
    } = $props();
</script>

<PopoverPortal {...portalProps}>
    <PopoverPrimitive.Content
        bind:ref
        data-slot="popover-content"
        {sideOffset}
        {align}
        class={cn("menu-surface flex w-72 flex-col gap-3 p-3 text-sm outline-hidden", className)}
        {...restProps}
    />
</PopoverPortal>
