<script lang="ts">
    import { AlertDialog as AlertDialogPrimitive } from "bits-ui";
    import { cn, type WithoutChild, type WithoutChildrenOrChild } from "../../internal/utils.js";
    import AlertDialogOverlay from "./alert-dialog-overlay.svelte";
    import AlertDialogPortal from "./alert-dialog-portal.svelte";
    import type { ComponentProps } from "svelte";

    let {
        ref = $bindable(null),
        class: className,
        size = "default",
        portalProps,
        ...restProps
    }: WithoutChild<AlertDialogPrimitive.ContentProps> & {
        size?: "default" | "sm";
        portalProps?: WithoutChildrenOrChild<ComponentProps<typeof AlertDialogPortal>>;
    } = $props();
</script>

<AlertDialogPortal {...portalProps}>
    <AlertDialogOverlay />
    <AlertDialogPrimitive.Content
        bind:ref
        data-slot="alert-dialog-content"
        data-size={size}
        class={cn(
            "bg-popover text-popover-foreground group/alert-dialog-content border-border fixed top-1/2 left-1/2 z-(--milo-layer-dialog) ui-overlay-reveal grid w-full -translate-x-1/2 -translate-y-1/2 gap-6 rounded-lg border p-5 text-sm shadow-lg outline-none data-[size=default]:max-w-xs data-[size=sm]:max-w-xs data-[size=default]:sm:max-w-lg",
            className
        )}
        {...restProps}
    />
</AlertDialogPortal>
