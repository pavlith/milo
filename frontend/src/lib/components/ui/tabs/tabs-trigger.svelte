<script lang="ts">
    import { Tabs as TabsPrimitive } from "bits-ui";
    import { cn } from "$lib/components/utils.js";

    let { ref = $bindable(null), class: className, ...restProps }: TabsPrimitive.TriggerProps = $props();
</script>

<TabsPrimitive.Trigger
    bind:ref
    data-slot="tabs-trigger"
    class={cn(
        "ui-focus text-muted-foreground hover:bg-accent hover:text-accent-foreground active:bg-pressed relative inline-flex h-full flex-1 items-center justify-center gap-1.5 rounded-sm px-2 text-sm font-medium whitespace-nowrap group-data-[orientation=vertical]/tabs:w-full group-data-[orientation=vertical]/tabs:justify-start disabled:pointer-events-none disabled:opacity-50",
        "data-[state=active]:bg-selection data-[state=active]:text-selection-foreground group-data-[variant=line]/tabs-list:data-[state=active]:shadow-[inset_0_-2px_var(--primary)]",
        "[&_svg:not([class*='size-'])]:size-toolbar-icon [&_svg]:pointer-events-none [&_svg]:shrink-0",
        className
    )}
    {...restProps}
/>
