<script lang="ts">
    import type { ComponentProps } from "svelte";
    import { cn } from "../internal/utils.js";
    import * as Dialog from "../components/dialog/index.ts";
    import ModalHeader from "./modal-header.svelte";
    import { modalWidths, type ModalSize } from "./modal-size.ts";

    let {
        ref = $bindable(null),
        title: dialogTitle,
        closeLabel,
        size = "md",
        requestClose,
        class: className,
        children,
        ...contentProps
    }: Omit<ComponentProps<typeof Dialog.Content>, "showCloseButton" | "title"> & {
        title: string;
        closeLabel: string;
        size?: ModalSize;
        /** Controlled forms route header dismissal through their own lifecycle. */
        requestClose?: () => void;
    } = $props();
</script>

<Dialog.Content
    bind:ref
    {...contentProps}
    showCloseButton={false}
    class={cn(
        "flex max-h-[calc(100dvh-2rem)] min-h-0 flex-col gap-0 overflow-hidden rounded-lg p-0",
        modalWidths[size],
        className,
    )}
>
    <ModalHeader>
        {#snippet title()}<Dialog.Title tabindex={-1} class="text-sm font-semibold">{dialogTitle}</Dialog.Title>{/snippet}
        {#snippet actions()}<Dialog.Close label={closeLabel} {requestClose} />{/snippet}
    </ModalHeader>
    {@render children()}
</Dialog.Content>
