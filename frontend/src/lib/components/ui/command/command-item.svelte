<script lang="ts">
    import { Command as CommandPrimitive } from "bits-ui";
    import CheckIcon from "@lucide/svelte/icons/check";
    import { cn } from "$lib/components/utils.js";

    let { ref = $bindable(null), class: className, children, ...restProps }: CommandPrimitive.ItemProps = $props();
</script>

<CommandPrimitive.Item
    bind:ref
    data-slot="command-item"
    class={cn(
        "menu-row data-selected:bg-selection data-selected:text-selection-foreground group/command-item",
        className
    )}
    {...restProps}
>
    {@render children?.()}
    <CheckIcon
        class="ml-auto opacity-0 group-has-data-[slot=command-shortcut]/command-item:hidden group-data-[checked=true]/command-item:opacity-100"
    />
</CommandPrimitive.Item>
