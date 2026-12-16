<!-- Adapted from shadcn-svelte (MIT), revision 78a393c93e3cdff2c8ea3a3b0d243092031c09e0. See pkgs/ui/licenses/shadcn-svelte-ai.md. -->
<script lang="ts">
	import { Collapsible } from "bits-ui";
	import { cn, type WithoutChild } from "../../internal/utils.js";
	

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithoutChild<Collapsible.ContentProps> = $props();
</script>

<Collapsible.Content
	bind:ref
	data-slot="trace-collapsible-content"
	class="min-w-0 overflow-hidden"
	{...restProps}
>
	<div
		data-slot="trace-collapsible-content-inner"
		class={cn(
			"min-w-0 wrap-break-word text-muted-foreground",
			className
		)}
	>
		{@render children?.()}
	</div>
</Collapsible.Content>
