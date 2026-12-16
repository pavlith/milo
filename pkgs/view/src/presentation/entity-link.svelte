<script lang="ts">
    import type { HTMLButtonAttributes } from "svelte/elements";

    let { children, ...attributes }: HTMLButtonAttributes = $props();
</script>

<button type="button" {...attributes} class={["ui-focus entity-link", attributes.class]}>{@render children?.()}</button>

<style>
    .entity-link {
        display: inline-flex;
        align-items: center;
        gap: var(--milo-space-2);
        max-inline-size: 100%;
        min-block-size: var(--milo-control);
        padding-inline: var(--milo-space-2);
        border-radius: var(--milo-radius-control);
        text-align: start;
    }
    button:not(:disabled):hover { background: var(--accent); color: var(--accent-foreground); }
    button:disabled { opacity: var(--milo-disabled-opacity); }
</style>
