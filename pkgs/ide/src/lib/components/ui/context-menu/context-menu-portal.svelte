<script lang="ts">
    import { useThemeScope } from "../../../settings/theme-context";
    const variables = useThemeScope();
	import { ContextMenu as ContextMenuPrimitive } from "bits-ui";

	let { children, ...restProps }: ContextMenuPrimitive.PortalProps = $props();
</script>

<ContextMenuPrimitive.Portal {...restProps}>
    <div class="ide" style="display:contents;{variables?.() ?? ''}">
        {@render children?.()}
    </div>
</ContextMenuPrimitive.Portal>
