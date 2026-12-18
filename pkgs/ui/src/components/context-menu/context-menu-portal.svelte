<script lang="ts">
    import { useUIStyleScope } from "../../internal/style-scope.js";
    const scope = useUIStyleScope();
    import { ContextMenu as ContextMenuPrimitive } from "bits-ui";

    let { children, ...restProps }: ContextMenuPrimitive.PortalProps = $props();
</script>

<ContextMenuPrimitive.Portal {...restProps}>
    {#if scope}
        <div class={scope.className} data-density={scope.density?.()} style="display:contents;{scope.style()}">
            {@render children?.()}
        </div>
    {:else}
        {@render children?.()}
    {/if}
</ContextMenuPrimitive.Portal>
