<script lang="ts">
    let { rows = 3 }: { rows?: number } = $props();
</script>

<div aria-hidden="true">
    {#each Array.from({ length: rows }) as _, index (index)}
        <span></span>
    {/each}
</div>

<style>
    div { display: grid; gap: var(--milo-space-2); }
    span {
        display: block;
        block-size: var(--milo-row);
        background: var(--muted);
        border-radius: var(--milo-radius-control);
    }
    @media (prefers-reduced-motion: no-preference) {
        span { animation: pulse calc(2 * var(--milo-motion-progress)) ease-in-out infinite; }
    }
    @keyframes pulse { 50% { opacity: var(--milo-disabled-opacity); } }
</style>
