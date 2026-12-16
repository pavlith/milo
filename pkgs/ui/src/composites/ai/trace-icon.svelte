<!-- Adapted from shadcn-svelte (MIT), revision 78a393c93e3cdff2c8ea3a3b0d243092031c09e0. See pkgs/ui/licenses/shadcn-svelte-ai.md. -->
<script lang="ts">
	import { cn, type WithElementRef } from "../../internal/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLSpanElement>> = $props();
</script>

<span
	bind:this={ref}
	data-slot="trace-icon"
	aria-hidden="true"
	class={cn(
		"flex size-toolbar-icon shrink-0 items-center justify-center [&_svg]:size-toolbar-icon [&_svg]:pointer-events-none",
		className
	)}
	{...restProps}
>
	{@render children?.()}
</span>
