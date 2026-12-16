<script lang="ts">
    import type { Snippet } from "svelte";
    import { cn } from "../internal/utils.js";
    import { modalWidths, type ModalSize } from "./modal-size.ts";

    let { children, size = "md", embedded = false, class: className }: {
        children: Snippet;
        size?: ModalSize;
        /** Embedded surfaces fill a host-owned dialog; they must not create another overlay. */
        embedded?: boolean;
        class?: string;
    } = $props();
</script>

<div
    data-slot="modal-layout"
    data-size={size}
    data-embedded={embedded || undefined}
    class={cn(
        "flex min-h-0 min-w-0 flex-col gap-0 overflow-hidden bg-popover text-popover-foreground",
        embedded ? "h-full w-full" : "h-[min(40rem,calc(100dvh-2rem))] w-full rounded-lg",
        !embedded && modalWidths[size],
        className,
    )}
>
    {@render children()}
</div>
