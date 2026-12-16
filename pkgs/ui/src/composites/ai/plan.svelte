<!-- Adapted from the shadcn-svelte AI Elements Plan pattern, revision 78a393c93e3cdff2c8ea3a3b0d243092031c09e0. -->
<script lang="ts">
    import { Circle, Route } from "@lucide/svelte";
    import Button from "../../components/button/button.svelte";
    import Trace from "./trace.svelte";
    import TraceLine from "./trace-line.svelte";
    import TraceIcon from "./trace-icon.svelte";
    import TraceTitle from "./trace-title.svelte";
    import TraceCollapsible from "./trace-collapsible.svelte";
    import TraceCollapsibleTrigger from "./trace-collapsible-trigger.svelte";
    import TraceCollapsibleContent from "./trace-collapsible-content.svelte";

    let { title, summary, steps, label, statusLabel, continueLabel, disabled = false, onContinue }: {
        title: string; summary: string; steps: readonly string[];
        label: string; statusLabel: string; continueLabel: string; disabled?: boolean; onContinue: () => void;
    } = $props();
</script>

<section class="plan" data-slot="agent-plan" aria-label={label}>
    <Trace>
        <TraceCollapsible open={true}>
            <TraceCollapsibleTrigger class="w-full">
                <TraceLine>
                    <TraceIcon><Route /></TraceIcon>
                    <TraceTitle class="whitespace-normal wrap-anywhere">{label}: {title}</TraceTitle>
                </TraceLine>
            </TraceCollapsibleTrigger>
            <TraceCollapsibleContent class="pt-2">
                <div class="body">
                    <p class="status">{statusLabel}</p>
                    {#if summary}<p class="summary">{summary}</p>{/if}
                    <ol class="steps">
                        {#each steps as step, index (index)}
                            <li>
                                <TraceLine status="pending" class="items-start opacity-100">
                                    <TraceIcon><Circle /></TraceIcon>
                                    <span class="step">{index + 1}. {step}</span>
                                </TraceLine>
                            </li>
                        {/each}
                    </ol>
                    <div class="actions">
                        <Button size="xs" variant="outline" {disabled} onclick={onContinue}>{continueLabel}</Button>
                    </div>
                </div>
            </TraceCollapsibleContent>
        </TraceCollapsible>
    </Trace>
</section>

<style>
    .plan { min-width: 0; border: var(--milo-border-width) solid var(--border); border-radius: var(--milo-radius-surface); padding: var(--milo-space-4); background: var(--background); }
    .body { display: grid; gap: var(--milo-space-4); }
    .status { font-size: var(--milo-text-caption); color: var(--muted-foreground); }
    .summary, .step { white-space: pre-wrap; overflow-wrap: anywhere; min-width: 0; color: var(--foreground); }
    .steps { display: grid; gap: var(--milo-space-3); padding: 0; margin: 0; list-style: none; }
    .steps li { min-width: 0; }
    .actions { display: flex; flex-wrap: wrap; justify-content: flex-end; }
</style>
