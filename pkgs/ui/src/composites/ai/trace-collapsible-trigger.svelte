<!-- Adapted from shadcn-svelte (MIT), revision 78a393c93e3cdff2c8ea3a3b0d243092031c09e0. See pkgs/ui/licenses/shadcn-svelte-ai.md. -->
<script lang="ts">
	import { Collapsible } from "bits-ui";
	import { ChevronRight } from "@lucide/svelte";
	import { cn, type WithoutChild } from "../../internal/utils.js";
	import TraceIcon from "./trace-icon.svelte";
	

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithoutChild<Collapsible.TriggerProps> = $props();
</script>

<Collapsible.Trigger
	bind:ref
	data-slot="trace-collapsible-trigger"
	class={cn(
		"group/trace-collapsible-trigger flex w-fit max-w-full min-w-0 cursor-pointer items-center gap-1 text-left text-muted-foreground transition-colors ui-focus rounded-sm hover:text-foreground has-[[data-status=error]]:text-destructive",
		className
	)}
	{...restProps}
>
	{@render children?.()}
	<TraceIcon class="transition-transform group-aria-expanded/trace-collapsible-trigger:rotate-90">
		<ChevronRight />
	</TraceIcon>
</Collapsible.Trigger>
