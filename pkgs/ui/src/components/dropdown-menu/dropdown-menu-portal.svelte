<script lang="ts">
    import { useUIStyleScope } from "../../internal/style-scope.js";
    const scope = useUIStyleScope();
    import { DropdownMenu as DropdownMenuPrimitive } from "bits-ui";

    let { children, ...restProps }: DropdownMenuPrimitive.PortalProps = $props();
</script>

<DropdownMenuPrimitive.Portal {...restProps}>
    {#if scope}
        <div class={scope.className} data-density={scope.density?.()} style="display:contents;{scope.style()}">
            {@render children?.()}
        </div>
    {:else}
        {@render children?.()}
    {/if}
</DropdownMenuPrimitive.Portal>
