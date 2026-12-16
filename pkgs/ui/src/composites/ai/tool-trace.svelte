<!-- Adapted from the upstream AI Elements Tool composition using the ported Trace primitives. -->
<script lang="ts">
    import { Check, CircleAlert, Ban, Wrench, LoaderCircle } from "@lucide/svelte";
    import type { Snippet } from "svelte";
    import Trace from "./trace.svelte";
    import TraceLine from "./trace-line.svelte";
    import TraceIcon from "./trace-icon.svelte";
    import TraceTitle from "./trace-title.svelte";
    import TraceCollapsible from "./trace-collapsible.svelte";
    import TraceCollapsibleTrigger from "./trace-collapsible-trigger.svelte";
    import TraceCollapsibleContent from "./trace-collapsible-content.svelte";

    let { title, detail, statusLabel, state, children }: {
        title: string; detail: string; statusLabel: string;
        state: "running" | "completed" | "rejected" | "error" | "pending"; children?: Snippet;
    } = $props();
    const Icon = $derived(state === "completed" ? Check : state === "rejected" ? Ban : state === "error" ? CircleAlert : state === "running" ? LoaderCircle : Wrench);
</script>

<Trace>
    <TraceCollapsible>
        <TraceCollapsibleTrigger class="w-full">
            <TraceLine status={state === "error" ? "error" : state === "running" ? "running" : state === "pending" ? "pending" : undefined}>
                <TraceIcon><Icon /></TraceIcon>
                <TraceTitle title={title}>{title} · {statusLabel}</TraceTitle>
            </TraceLine>
        </TraceCollapsibleTrigger>
        <TraceCollapsibleContent class="pt-1">
            <div class="details">
                {#if detail}<pre>{detail}</pre>{/if}
                {@render children?.()}
            </div>
        </TraceCollapsibleContent>
    </TraceCollapsible>
</Trace>

<style>
    .details { border-inline-start: var(--milo-border-width) solid var(--border); margin-inline-start: var(--milo-space-4); padding-inline-start: var(--milo-space-4); font-size: var(--milo-text-caption); overflow-wrap: anywhere; }
    pre { white-space: pre-wrap; overflow-wrap: anywhere; margin-block-end: var(--milo-space-2); }
</style>
