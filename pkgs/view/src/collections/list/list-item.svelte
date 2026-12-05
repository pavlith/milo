<script lang="ts">
    import type { Snippet } from "svelte";
    import type { HTMLLiAttributes } from "svelte/elements";

    let { children, leading, secondary, trailing, selected, active, disabled, separator, ...attributes }: HTMLLiAttributes & {
        children: Snippet;
        leading?: Snippet;
        secondary?: Snippet;
        trailing?: Snippet;
        selected?: boolean;
        active?: boolean;
        disabled?: boolean;
        separator?: boolean;
    } = $props();
    let composed = $derived(!!(leading || secondary || trailing));
</script>

<li {...attributes} class={[attributes.class, composed && "view-item", separator && "separator"]}
    data-selected={selected || undefined} aria-current={active ? "true" : attributes["aria-current"]}
    aria-disabled={disabled || attributes["aria-disabled"]}>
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
    li[aria-disabled="true"] { opacity: .65; }
    .separator { border-block-end: var(--milo-border-width) solid var(--border); }
</style>
