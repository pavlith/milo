<script lang="ts">
    import { useThemeScope } from "../../../settings/theme-context";
    const variables = useThemeScope();
	import { Dialog as DialogPrimitive } from "bits-ui";

	let { children, ...restProps }: DialogPrimitive.PortalProps = $props();
</script>

<DialogPrimitive.Portal {...restProps}>
    <div class="ide" style="display:contents;{variables?.() ?? ''}">
        {@render children?.()}
    </div>
</DialogPrimitive.Portal>
