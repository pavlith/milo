<script lang="ts">
    import { Button } from "$lib/components/ui/button";
    import { X } from "@lucide/svelte";
    import { Dialog as DialogPrimitive } from "bits-ui";

    let { label }: { label: string } = $props();
</script>

<DialogPrimitive.Close data-slot="dialog-close">
    {#snippet child({ props })}
        <Button {...props} variant="ghost" size="icon-xs" aria-label={label} title={label}>
            <X />
        </Button>
    {/snippet}
</DialogPrimitive.Close>
