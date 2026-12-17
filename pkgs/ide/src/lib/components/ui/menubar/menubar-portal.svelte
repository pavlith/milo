<script lang="ts">
    import { useThemeScope } from "../../../settings/theme-context";
    const variables = useThemeScope();
	import { Menubar as MenubarPrimitive } from "bits-ui";

	let { children, ...restProps }: MenubarPrimitive.PortalProps = $props();
</script>

<MenubarPrimitive.Portal {...restProps}>
    <div class="ide" style="display:contents;{variables?.() ?? ''}">
        {@render children?.()}
    </div>
</MenubarPrimitive.Portal>
