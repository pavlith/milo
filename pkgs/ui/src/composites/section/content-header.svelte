<script lang="ts">
    import type { Snippet } from "svelte";
    import Toolbar from "../toolbar/toolbar.svelte";

    let { label, title, icon, summary, actions, overflow, busy, variant = "default" }: {
        label: string;
        title?: string;
        icon?: Snippet;
        summary?: Snippet;
        actions?: Snippet;
        overflow?: Snippet;
        busy?: boolean;
        variant?: "default" | "inspector";
    } = $props();
</script>

<Toolbar class="content-header" aria-label={label} {busy}>
    {#if title || icon || summary}
        <div class="identity" class:inspector={variant === "inspector"}>
            {#if icon}<span class="icon">{@render icon()}</span>{/if}
            <div class="copy">
                {#if title}<h2>{title}</h2>{/if}
                {#if summary}<div class="summary">{@render summary()}</div>{/if}
            </div>
        </div>
    {/if}
    {#if actions || overflow}
        <div class="actions" class:inspector={variant === "inspector"}>
            {@render actions?.()}
            {@render overflow?.()}
        </div>
    {/if}
</Toolbar>

<style>
    .identity, .actions { display: flex; align-items: center; gap: var(--milo-space-3); min-inline-size: 0; }
    .identity { flex: 1 1 auto; }
    .identity.inspector { flex: 1 1 8rem; gap: var(--milo-sidebar-label-gap); align-items: flex-start; }
    .identity.inspector > .icon {
        display: grid;
        place-items: center;
        inline-size: var(--milo-inspector-identity-size);
        block-size: var(--milo-inspector-identity-size);
        background: var(--muted);
        color: var(--muted-foreground);
        border-radius: var(--milo-radius-control);
    }
    .identity.inspector > .icon :global(.milo-ui-avatar),
    .identity.inspector > .icon :global(img) {
        inline-size: 100%;
        block-size: 100%;
        object-fit: cover;
    }
    .actions.inspector { gap: var(--milo-space-1); flex: none; }
    .actions { flex-wrap: wrap; margin-inline-start: auto; }
    .icon { display: flex; flex: none; }
    .icon :global(svg) { inline-size: var(--milo-icon-size); block-size: var(--milo-icon-size); }
    .copy { min-inline-size: 0; overflow-wrap: anywhere; }
    h2 { margin: 0; font-size: var(--milo-text-title); font-weight: 600; }
    .summary { color: var(--muted-foreground); }
    .identity.inspector h2 { font-size: var(--milo-text-comfortable); line-height: var(--milo-leading-body); }
    .identity.inspector .summary { font-size: var(--milo-text-caption); }
    @container milo-inspector (max-width: 224px) {
        .identity.inspector { flex-basis: 100%; gap: var(--milo-space-2); }
        .actions.inspector { margin-inline-start: 0; }
    }
</style>
