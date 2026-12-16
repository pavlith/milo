<script lang="ts">
    import { buttonVariants } from "@milo-platform/ui/button";
    import { DropdownMenu, DropdownMenuTrigger, DropdownMenuContent, DropdownMenuItem } from "@milo-platform/ui/dropdown-menu";
    import type { Snippet } from "svelte";
    let { label, value, options, disabled, change, trigger }: {
        label: string;
        value?: string;
        options: readonly { value: string; label: string }[];
        disabled?: boolean;
        change: (value: string) => void;
        trigger?: Snippet;
    } = $props();
    let current = $derived(options.find(item => item.value === value)?.label ?? label);
</script>

<DropdownMenu>
    <DropdownMenuTrigger type="button" class={buttonVariants({ variant: "ghost", size: "xs" })}
        aria-label={label + (value !== undefined ? " · " + current : "")} title={label} {disabled}>
        {#if trigger}{@render trigger()}{:else}{current}{/if}
    </DropdownMenuTrigger>
    <DropdownMenuContent>
        {#each options as option (option.value)}
            <DropdownMenuItem onSelect={() => change(option.value)} disabled={value !== undefined && option.value === value}>
                {option.label}
            </DropdownMenuItem>
        {/each}
    </DropdownMenuContent>
</DropdownMenu>
