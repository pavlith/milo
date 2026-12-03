<script lang="ts">
    import { Command as CommandPrimitive } from "bits-ui";
    import * as InputGroup from "$lib/components/ui/input-group/index.js";
    import SearchIcon from "@lucide/svelte/icons/search";
    import { cn } from "$lib/components/utils.js";

    let {
        ref = $bindable(null),
        class: className,
        value = $bindable(""),
        ...restProps
    }: CommandPrimitive.InputProps = $props();
</script>

<div data-slot="command-input-wrapper" class="p-1 pb-0">
    <InputGroup.Root
        class="bg-background h-8 focus-within:border-ring focus-within:ring-ring focus-within:ring-1 *:data-[slot=input-group-addon]:pl-2! [&_input:focus-visible]:outline-none!"
    >
        <CommandPrimitive.Input
            {value}
            data-slot="command-input"
            class={cn("w-full text-sm outline-hidden disabled:cursor-not-allowed disabled:opacity-50", className)}
            {...restProps}
        >
            {#snippet child({ props })}
                <InputGroup.Input {...props} bind:value bind:ref />
            {/snippet}
        </CommandPrimitive.Input>
        <InputGroup.Addon>
            <SearchIcon class="size-toolbar-icon shrink-0" />
        </InputGroup.Addon>
    </InputGroup.Root>
</div>
