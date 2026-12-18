<script lang="ts">
    import { useUIStyleScope } from "../../internal/style-scope.js";
    const scope = useUIStyleScope();
    import { Dialog as DialogPrimitive } from "bits-ui";

    let { children, ...restProps }: DialogPrimitive.PortalProps = $props();
</script>

<DialogPrimitive.Portal {...restProps}>
    {#if scope}
        <div class={scope.className} data-density={scope.density?.()} style="display:contents;{scope.style()}">
            {@render children?.()}
        </div>
    {:else}
        {@render children?.()}
    {/if}
</DialogPrimitive.Portal>
