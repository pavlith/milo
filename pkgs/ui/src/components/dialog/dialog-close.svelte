<script lang="ts">
    import { Button } from "../button/index.js";
    import X from "@lucide/svelte/icons/x";
    import { Dialog as DialogPrimitive } from "bits-ui";

    let { label, requestClose }: { label: string; requestClose?: () => void } = $props();
</script>

{#if requestClose}
    <Button data-slot="dialog-close" variant="ghost" size="icon-xs" aria-label={label} title={label} onclick={requestClose}>
        <X aria-hidden="true" />
    </Button>
{:else}
    <DialogPrimitive.Close data-slot="dialog-close">
        {#snippet child({ props })}
            <Button {...props} variant="ghost" size="icon-xs" aria-label={label} title={label}>
                <X aria-hidden="true" />
            </Button>
        {/snippet}
    </DialogPrimitive.Close>
{/if}
