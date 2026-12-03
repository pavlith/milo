<script lang="ts">
    import { DropdownMenu as DropdownMenuPrimitive } from "bits-ui";
    import { cn, type WithoutChildrenOrChild } from "$lib/components/utils.js";
    import DropdownMenuPortal from "./dropdown-menu-portal.svelte";
    import type { ComponentProps } from "svelte";

    let {
        ref = $bindable(null),
        sideOffset = 4,
        align = "start",
        collisionPadding = 8,
        portalProps,
        class: className,
        ...restProps
    }: DropdownMenuPrimitive.ContentProps & {
        portalProps?: WithoutChildrenOrChild<ComponentProps<typeof DropdownMenuPortal>>;
    } = $props();
</script>

<DropdownMenuPortal {...portalProps}>
    <DropdownMenuPrimitive.Content
        bind:ref
        data-slot="dropdown-menu-content"
        {sideOffset}
        {align}
        {collisionPadding}
        class={cn(
            "menu-surface max-h-(--bits-dropdown-menu-content-available-height) w-max max-w-[calc(100vw-1rem)] min-w-[min(8rem,calc(100vw-1rem))] overflow-x-hidden overflow-y-auto",
            className
        )}
        {...restProps}
    />
</DropdownMenuPortal>
