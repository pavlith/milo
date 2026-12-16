<!-- Adapted from shadcn-svelte (MIT), revision 78a393c93e3cdff2c8ea3a3b0d243092031c09e0. See pkgs/ui/licenses/shadcn-svelte-ai.md. -->
<script lang="ts">
	import { Textarea } from "../textarea/index.js";
	import { cn } from "../../internal/utils.js";
	import type { ComponentProps } from "svelte";

	let {
		ref = $bindable(null),
		value = $bindable(),
		class: className,
		...props
	}: ComponentProps<typeof Textarea> = $props();
</script>

<Textarea
	bind:ref
	data-slot="input-group-control"
	class={cn("flex-1 resize-none rounded-none border-0 bg-transparent shadow-none ring-0 focus-visible:ring-0 focus-visible:outline-none", className)}
	bind:value
	{...props}
/>
