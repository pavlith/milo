<script lang="ts">
    import type { Snippet } from "svelte";
    import type { HTMLLiAttributes } from "svelte/elements";

    let { children, leading, secondary, trailing, selected, active, disabled, separator, interactive = false, ...attributes }: HTMLLiAttributes & {
        children: Snippet;
        leading?: Snippet;
        secondary?: Snippet;
        trailing?: Snippet;
        selected?: boolean;
        active?: boolean;
        disabled?: boolean;
        separator?: boolean;
        interactive?: boolean;
    } = $props();
    let composed = $derived(!!(leading || secondary || trailing));
</script>

<li {...attributes} class={[attributes.class, composed && "view-item", separator && "separator", interactive && "interactive"]}
    data-selected={selected || undefined} aria-current={active ? "true" : attributes["aria-current"]}
    data-disabled={disabled || undefined}>
    {#if composed}
        {@render leading?.()}
        <div class="main">
            {@render children()}
            {#if secondary}<div class="secondary">{@render secondary()}</div>{/if}
        </div>
        {@render trailing?.()}
    {:else}
        {@render children()}
    {/if}
</li>

<style>
    .view-item { display: flex; align-items: center; gap: var(--milo-space-3); min-block-size: var(--milo-row); }
    .main { flex: 1 1 0; min-inline-size: 0; overflow-wrap: anywhere; }
    .secondary { color: var(--muted-foreground); }
    li[data-selected] { background: var(--selection); color: var(--selection-foreground); }
    li[data-selected] .secondary { color: inherit; }
    li[data-disabled] { opacity: var(--milo-disabled-opacity); }
    .interactive { border-radius: var(--milo-radius-control); transition: background-color var(--milo-motion-fast), color var(--milo-motion-fast); }
    .interactive:not([data-selected], [data-disabled]):is(:hover, :focus-within) { background: var(--accent); color: var(--accent-foreground); }
    .interactive[data-selected] :global(small) { color: inherit; }
    .separator { border-block-end: var(--milo-border-width) solid var(--border); }
</style>
