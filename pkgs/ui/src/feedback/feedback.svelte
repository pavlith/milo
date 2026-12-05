<script module lang="ts">
    import type { Snippet } from "svelte";
    import type { HTMLAttributes } from "svelte/elements";

    export type FeedbackProps = Omit<HTMLAttributes<HTMLElement>, "children" | "title"> & {
        message: string;
        description?: string;
        icon?: Snippet;
        action?: Snippet;
        secondary?: Snippet;
        fullPage?: boolean;
    };
</script>

<script lang="ts">
    import Toolbar from "../composites/toolbar/toolbar.svelte";

    let { message, description, icon, action, secondary, fullPage, tone, role, class: className, ...attributes }: FeedbackProps & {
        tone?: "error" | "muted";
    } = $props();
</script>

{#if description || icon || action || secondary || fullPage}
    <div {...attributes} class={["feedback", fullPage && "full-page", className]} data-tone={tone}>
        <div {role} class="message">
            {@render icon?.()}
            <div>
                <p>{message}</p>
                {#if description}<p class="description">{description}</p>{/if}
            </div>
        </div>
        {#if action || secondary}<Toolbar>{@render action?.()}{@render secondary?.()}</Toolbar>{/if}
    </div>
{:else}
    <p {...attributes} {role} class={className} data-tone={tone}>{message}</p>
{/if}

<style>
    .feedback { display: grid; gap: var(--milo-space-3); min-inline-size: 0; overflow-wrap: anywhere; }
    .message { display: flex; align-items: start; gap: var(--milo-space-3); }
    .message p { margin: 0; }
    .full-page { place-content: center; min-block-size: min(100%, 12rem); padding: var(--milo-space-8); }
    .full-page p:first-child { font-weight: 600; }
    .description, [data-tone="muted"] { color: var(--muted-foreground); }
    [data-tone="error"] { color: var(--destructive); }
</style>
