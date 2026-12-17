<script lang="ts">
    import { useThemeScope } from "../../../settings/theme-context";
    const variables = useThemeScope();
	import { Tooltip as TooltipPrimitive } from "bits-ui";

	let { children, ...restProps }: TooltipPrimitive.PortalProps = $props();
</script>

<TooltipPrimitive.Portal {...restProps}>
    <div class="ide" style="display:contents;{variables?.() ?? ''}">
        {@render children?.()}
    </div>
</TooltipPrimitive.Portal>
