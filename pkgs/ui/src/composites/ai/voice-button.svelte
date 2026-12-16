<script lang="ts">
    import { AudioLines, Square } from "@lucide/svelte";
    import Button from "../../components/button/button.svelte";
    import * as Tooltip from "../../components/tooltip/index";
    let { active, disabled = false, label, toggle }: {
        active: boolean; disabled?: boolean; label: string; toggle: () => void;
    } = $props();
</script>

<Tooltip.Provider>
    <Tooltip.Root>
        <Tooltip.Trigger>
            {#snippet child({ props })}
                <Button {...props} type="button" size="icon-sm" variant={active ? "outline" : "ghost"}
                    aria-label={label} aria-pressed={active} {disabled} onclick={toggle}>
                    {#if active}<Square aria-hidden="true" />{:else}<AudioLines aria-hidden="true" />{/if}
                </Button>
            {/snippet}
        </Tooltip.Trigger>
        <Tooltip.Content>{label}</Tooltip.Content>
    </Tooltip.Root>
</Tooltip.Provider>
