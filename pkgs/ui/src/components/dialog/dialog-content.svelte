<script lang="ts">
    import { useUILabels } from "../../internal/labels.js";
    import { Dialog as DialogPrimitive } from "bits-ui";
    import XIcon from "@lucide/svelte/icons/x";
    import { Button } from "../button/index.js";
    import { cn, type WithoutChildrenOrChild } from "../../internal/utils.js";
    import DialogOverlay from "./dialog-overlay.svelte";
    import DialogPortal from "./dialog-portal.svelte";
    import type { Snippet } from "svelte";
    import type { ComponentProps } from "svelte";

    const labels = useUILabels();
    let {
        ref = $bindable(null),
        class: className,
        portalProps,
        children,
        showCloseButton = true,
        ...restProps
    }: WithoutChildrenOrChild<DialogPrimitive.ContentProps> & {
        portalProps?: WithoutChildrenOrChild<ComponentProps<typeof DialogPortal>>;
        children: Snippet;
        showCloseButton?: boolean;
    } = $props();
</script>

<DialogPortal {...portalProps}>
    <DialogOverlay />
    <DialogPrimitive.Content
        bind:ref
        data-slot="dialog-content"
        class={cn(
            "bg-popover text-popover-foreground border-border fixed top-1/2 left-1/2 z-(--milo-layer-dialog) ui-overlay-reveal grid w-full max-w-[calc(100%_-_2rem)] -translate-x-1/2 -translate-y-1/2 gap-6 rounded-lg border p-5 text-sm shadow-lg outline-none sm:max-w-md",
            className
        )}
        {...restProps}
    >
        {@render children?.()}
        {#if showCloseButton}
            <DialogPrimitive.Close data-slot="dialog-close">
                {#snippet child({ props })}
                    <Button variant="ghost" class="absolute top-4 right-4" size="icon-sm" {...props}>
                        <XIcon />
                        <span class="sr-only">{$labels.close}</span>
                    </Button>
                {/snippet}
            </DialogPrimitive.Close>
        {/if}
    </DialogPrimitive.Content>
</DialogPortal>
