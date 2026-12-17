<script lang="ts">
    import { codicon } from './codicons';
    import type { Component } from 'svelte';
    let {
        icon: Glyph,
        size = 16,
        label,
    }: { icon: string | Component<{ size?: number }>; size?: number; label?: string } = $props();
</script>

<span
    class="inline-flex shrink-0"
    role={label ? 'img' : undefined}
    aria-label={label}
    aria-hidden={!label}
>
    {#if typeof Glyph === 'string'}
        <span class="codicon codicon-glyph" style:font-size={size + 'px'}>{codicon(Glyph)}</span>
    {:else}<Glyph {size} />{/if}
</span>
