<script lang="ts">
    import type { Snippet } from "svelte";
    let { name, secondary, icon }: { name: string; secondary?: string; icon?: Snippet } = $props();
</script>

<span class="entity-label">
    {#if icon}<span class="icon">{@render icon()}</span>{/if}
    <span class="copy">
        <span class="name">{name}</span>
        {#if secondary}<small>{secondary}</small>{/if}
    </span>
</span>

<style>
    .entity-label { display: inline-flex; align-items: center; min-inline-size: 0; max-inline-size: 100%; gap: var(--milo-space-3); }
    .icon { display: flex; flex: none; }
    .icon > :global(svg) { inline-size: var(--milo-icon-size); block-size: var(--milo-icon-size); }
    .copy { display: grid; min-inline-size: 0; overflow-wrap: anywhere; }
    .name { font-weight: 500; }
    small { color: var(--muted-foreground); }
</style>
