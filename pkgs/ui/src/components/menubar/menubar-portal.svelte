<script lang="ts">
    import { useUIStyleScope } from "../../internal/style-scope.js";
    const scope = useUIStyleScope();
    import { Menubar as MenubarPrimitive } from "bits-ui";

    let { children, ...restProps }: MenubarPrimitive.PortalProps = $props();
</script>

<MenubarPrimitive.Portal {...restProps}>
    {#if scope}
        <div class={scope.className} data-density={scope.density?.()} style="display:contents;{scope.style()}">
            {@render children?.()}
        </div>
    {:else}
        {@render children?.()}
    {/if}
</MenubarPrimitive.Portal>
