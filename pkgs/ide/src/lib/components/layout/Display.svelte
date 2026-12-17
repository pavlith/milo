<script lang="ts">
    import type { Snippet } from 'svelte';
    let {
        children,
        visible = true,
        keepMounted = false,
    }: { children: Snippet; visible?: boolean; keepMounted?: boolean } = $props();
</script>

{#if visible || keepMounted}
    <div hidden={!visible} class:contents={visible}>{@render children()}</div>
{/if}
