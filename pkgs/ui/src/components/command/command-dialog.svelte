<script lang="ts">
    import { useUILabels } from "../../internal/labels.js";
    import * as Dialog from "../dialog/index.js";
    import { cn, type WithoutChildrenOrChild } from "../../internal/utils.js";
    import Command from "./command.svelte";
    import type { Command as CommandPrimitive, Dialog as DialogPrimitive } from "bits-ui";
    import type { Snippet } from "svelte";

    const labels = useUILabels();
    let {
        open = $bindable(false),
        ref = $bindable(null),
        value = $bindable(""),
        title,
        description,
        showCloseButton = false,
        onOpenAutoFocus,
        onCloseAutoFocus,
        portalProps,
        children,
        class: className,
        ...restProps
    }: WithoutChildrenOrChild<DialogPrimitive.RootProps> &
        WithoutChildrenOrChild<CommandPrimitive.RootProps> & {
            portalProps?: DialogPrimitive.PortalProps;
            onOpenAutoFocus?: DialogPrimitive.ContentProps["onOpenAutoFocus"];
            onCloseAutoFocus?: DialogPrimitive.ContentProps["onCloseAutoFocus"];
            children: Snippet;
            title?: string;
            description?: string;
            showCloseButton?: boolean;
            class?: string;
        } = $props();
</script>

<Dialog.Root bind:open>
    <Dialog.Content
        {onOpenAutoFocus}
        {onCloseAutoFocus}
        class={cn(
            "top-1/3 translate-y-0 overflow-hidden rounded-xl! p-0",
            showCloseButton &&
                "**:data-[slot=command-input-wrapper]:pr-10 [&>[data-slot=dialog-close]]:top-1 [&>[data-slot=dialog-close]]:right-1",
            className
        )}
        {showCloseButton}
        {portalProps}
    >
        <Dialog.Header class="sr-only">
            <Dialog.Title>{title ?? $labels.commandTitle}</Dialog.Title>
            <Dialog.Description>{description ?? $labels.commandDescription}</Dialog.Description>
        </Dialog.Header>
        <Command {...restProps} bind:value bind:ref {children} />
    </Dialog.Content>
</Dialog.Root>
