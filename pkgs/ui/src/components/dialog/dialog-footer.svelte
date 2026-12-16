<script lang="ts">
    import type { HTMLAttributes } from "svelte/elements";
    import { cn } from "../../internal/utils.js";

    let { children, class: className, ...props }: HTMLAttributes<HTMLDivElement> = $props();
</script>

<div data-slot="dialog-footer" class={cn("flex flex-wrap justify-end gap-2", className)} {...props}>
    {@render children?.()}
</div>
