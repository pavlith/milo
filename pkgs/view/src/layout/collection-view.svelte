<script lang="ts">
    import type { ComponentProps, Snippet } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import PageStatus from "../feedback/page-status.svelte";

    let { children, toolbar, feedback, feedbackAfter = false, pagination, next, ...status }: ComponentProps<typeof PageStatus> & {
        children: Snippet;
        toolbar?: Snippet;
        feedback?: Snippet;
        feedbackAfter?: boolean;
        pagination?: Snippet;
        next?: { label: string; load: () => void; class?: string };
    } = $props();
</script>

{#snippet pageFeedback()}
    {#if feedback}{@render feedback()}{:else}<PageStatus {...status} />{/if}
{/snippet}

{@render toolbar?.()}
{#if !feedbackAfter}{@render pageFeedback()}{/if}
{@render children()}
{#if feedbackAfter}{@render pageFeedback()}{/if}
{#if pagination}
    {@render pagination()}
{:else if next}
    <Button class={next.class} variant="outline" disabled={status.page.loading} onclick={next.load}>{next.label}</Button>
{/if}
