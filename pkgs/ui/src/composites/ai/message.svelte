<!-- Adapted from shadcn-svelte (MIT), revision 78a393c93e3cdff2c8ea3a3b0d243092031c09e0. See pkgs/ui/licenses/shadcn-svelte-ai.md. -->
<script lang="ts">
	import { cn, type WithElementRef } from "../../internal/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		class: className,
		align = "start",
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLDivElement>> & {
		align?: "start" | "end";
	} = $props();
</script>

<div
	bind:this={ref}
	data-slot="message"
	data-align={align}
	class={cn(
		"group/message relative flex w-full min-w-0 data-[align=end]:flex-row-reverse",
		className
	)}
	{...restProps}
>
	{@render children?.()}
</div>
