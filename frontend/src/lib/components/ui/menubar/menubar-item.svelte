<script lang="ts">
    import { Menubar as MenubarPrimitive } from "bits-ui";
    import { cn } from "$lib/components/utils.js";

    let {
        ref = $bindable(null),
        class: className,
        inset = undefined,
        variant = "default",
        ...restProps
    }: MenubarPrimitive.ItemProps & {
        inset?: boolean;
        variant?: "default" | "destructive";
    } = $props();
</script>

<MenubarPrimitive.Item
    bind:ref
    data-slot="menubar-item"
    data-inset={inset}
    data-variant={variant}
    class={cn("menu-row group/menubar-item data-[variant=destructive]:text-destructive", className)}
    {...restProps}
/>
