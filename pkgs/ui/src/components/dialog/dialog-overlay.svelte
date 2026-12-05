<script lang="ts">
    import { Dialog as DialogPrimitive } from "bits-ui";
    import { cn } from "../../internal/utils.js";

    let { ref = $bindable(null), class: className, ...restProps }: DialogPrimitive.OverlayProps = $props();
</script>

<DialogPrimitive.Overlay
    bind:ref
    data-slot="dialog-overlay"
    class={cn("fixed inset-0 isolate z-(--milo-layer-dialog) ui-overlay-reveal bg-scrim", className)}
    {...restProps}
/>
