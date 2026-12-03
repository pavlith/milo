<script lang="ts">
    import { Menubar as MenubarPrimitive } from "bits-ui";
    import { cn } from "$lib/components/utils.js";

    let { ref = $bindable(null), class: className, ...restProps }: MenubarPrimitive.TriggerProps = $props();
</script>

<MenubarPrimitive.Trigger
    bind:ref
    data-slot="menubar-trigger"
    class={cn(
        "ui-focus hover:bg-accent active:bg-pressed aria-expanded:bg-selection aria-expanded:text-selection-foreground flex items-center rounded-sm px-2 py-1 text-sm font-medium select-none",
        className
    )}
    {...restProps}
/>
