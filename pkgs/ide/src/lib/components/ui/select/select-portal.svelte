<script lang="ts">
    import { useThemeScope } from "../../../settings/theme-context";
    const variables = useThemeScope();
	import { Select as SelectPrimitive } from "bits-ui";

	let { children, ...restProps }: SelectPrimitive.PortalProps = $props();
</script>

<SelectPrimitive.Portal {...restProps}>
    <div class="ide" style="display:contents;{variables?.() ?? ''}">
        {@render children?.()}
    </div>
</SelectPrimitive.Portal>
