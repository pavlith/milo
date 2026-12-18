<script lang="ts">
    import { useUIStyleScope } from "../../internal/style-scope.js";
    const scope = useUIStyleScope();
    import { Tooltip as TooltipPrimitive } from "bits-ui";

    let { children, ...restProps }: TooltipPrimitive.PortalProps = $props();
</script>

<TooltipPrimitive.Portal {...restProps}>
    {#if scope}
        <div class={scope.className} data-density={scope.density?.()} style="display:contents;{scope.style()}">
            {@render children?.()}
        </div>
    {:else}
        {@render children?.()}
    {/if}
</TooltipPrimitive.Portal>
