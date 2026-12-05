<script lang="ts">
    import { AlertDialog as AlertDialogPrimitive } from "bits-ui";
    import { cn } from "../../internal/utils.js";

    let { ref = $bindable(null), class: className, ...restProps }: AlertDialogPrimitive.OverlayProps = $props();
</script>

<AlertDialogPrimitive.Overlay
    bind:ref
    data-slot="alert-dialog-overlay"
    class={cn("fixed inset-0 z-(--milo-layer-dialog) ui-overlay-reveal bg-scrim", className)}
    {...restProps}
/>
