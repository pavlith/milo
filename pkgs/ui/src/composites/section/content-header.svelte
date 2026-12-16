<script lang="ts">
    import type { Snippet } from "svelte";
    import Toolbar from "../toolbar/toolbar.svelte";

    let { label, title, icon, summary, actions, overflow, busy }: {
        label: string;
        title?: string;
        icon?: Snippet;
        summary?: Snippet;
        actions?: Snippet;
        overflow?: Snippet;
        busy?: boolean;
    } = $props();
</script>

<Toolbar class="content-header" aria-label={label} {busy}>
    {#if title || icon || summary}
        <div class="identity">
            {#if icon}<span class="icon">{@render icon()}</span>{/if}
            <div class="copy">
                {#if title}<h2>{title}</h2>{/if}
                {#if summary}<div class="summary">{@render summary()}</div>{/if}
            </div>
        </div>
    {/if}
    {#if actions || overflow}
        <div class="actions">
            {@render actions?.()}
            {@render overflow?.()}
        </div>
    {/if}
</Toolbar>

<style>
    .identity, .actions { display: flex; align-items: center; gap: var(--milo-space-3); min-inline-size: 0; }
    .identity { flex: 1 1 auto; }
    .actions { flex-wrap: wrap; margin-inline-start: auto; }
    .icon { display: flex; flex: none; }
    .icon :global(svg) { inline-size: var(--milo-icon-size); block-size: var(--milo-icon-size); }
    .copy { min-inline-size: 0; overflow-wrap: anywhere; }
    h2 { margin: 0; font-size: var(--milo-text-title); font-weight: 600; }
    .summary { color: var(--muted-foreground); }
</style>
