<!-- Adapted from shadcn-svelte (MIT), revision 78a393c93e3cdff2c8ea3a3b0d243092031c09e0. See pkgs/ui/licenses/shadcn-svelte-ai.md. -->
<script lang="ts">
	import { Collapsible } from "bits-ui";
	import { cn } from "../../internal/utils.js";
	

	let {
		ref = $bindable(null),
		open = $bindable(false),
		class: className,
		...restProps
	}: Collapsible.RootProps = $props();
</script>

<Collapsible.Root
	bind:ref
	bind:open
	data-slot="trace-collapsible"
	class={cn("flex w-full min-w-0 flex-col", className)}
	{...restProps}
/>
