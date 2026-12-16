<script lang="ts" generics="T extends string">
    import { Check, ChevronDown, ShieldCheck } from "@lucide/svelte";
    import Button from "../../components/button/button.svelte";
    import { DropdownMenu, DropdownMenuTrigger, DropdownMenuContent, DropdownMenuItem } from "../../components/dropdown-menu/index.js";

    let { value = $bindable(), label, options, disabled = false }: {
        value: T;
        label: string;
        options: readonly { value: T; label: string; description?: string }[];
        disabled?: boolean;
    } = $props();
    const selected = $derived(options.find(option => option.value === value));
</script>

<DropdownMenu>
    <DropdownMenuTrigger disabled={disabled}>
        {#snippet child({ props })}
            <Button {...props} {disabled} size="xs" variant="outline" class="rounded-full min-w-0"
                aria-label={label + ": " + (selected?.label ?? "")} title={selected?.description ?? label}>
                <ShieldCheck aria-hidden="true" />
                <span class="truncate">{selected?.label ?? label}</span>
                <ChevronDown aria-hidden="true" />
            </Button>
        {/snippet}
    </DropdownMenuTrigger>
    <DropdownMenuContent align="start" side="top" class="max-w-72">
        {#each options as option (option.value)}
            <DropdownMenuItem onSelect={() => { if (!disabled) value = option.value; }} aria-current={value === option.value ? "true" : undefined}>
                <span class="grid min-w-0 flex-1 gap-1">
                    <span>{option.label}</span>
                    {#if option.description}<span class="whitespace-normal text-xs text-muted-foreground">{option.description}</span>{/if}
                </span>
                {#if value === option.value}<Check aria-hidden="true" />{/if}
            </DropdownMenuItem>
        {/each}
    </DropdownMenuContent>
</DropdownMenu>
