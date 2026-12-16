<script lang="ts">
    let { level = 0, active = false }: { level?: number; active?: boolean } = $props();
    const weights = [0.35, 0.7, 1, 0.6, 0.4];
</script>

<span class="waveform" aria-hidden="true">
    {#each weights as weight, index (index)}
        <span class="bar" style:--scale={active ? 0.2 + Math.min(level, 1) * weight * 0.8 : 0.2}></span>
    {/each}
</span>

<style>
    .waveform { display: inline-flex; height: 1rem; align-items: center; gap: 2px; color: var(--primary); }
    .bar { width: 2px; height: 100%; border-radius: var(--milo-radius-control); background: currentColor; transform: scaleY(var(--scale)); transition: transform 80ms ease-out; }
    @media (prefers-reduced-motion: reduce) { .bar { transition: none; } }
</style>
