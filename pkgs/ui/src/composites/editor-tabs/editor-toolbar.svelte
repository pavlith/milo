<script lang="ts">
    import type { Snippet } from "svelte";
    import Toolbar from "../toolbar/toolbar.svelte";
    let { label, tabs, children }: { label: string; tabs: Snippet; children?: Snippet } = $props();
</script>

<div class="editor-toolbar">
    <div class="tabs" onwheel={(event) => {
        if (event.ctrlKey || event.shiftKey) return;
        const element = event.currentTarget;
        if (element.scrollWidth <= element.clientWidth) return;
        element.scrollLeft += event.deltaY || event.deltaX;
        event.preventDefault();
    }}>{@render tabs()}</div>
    {#if children}<Toolbar variant="chrome" keyboard aria-label={label}>{@render children()}</Toolbar>{/if}
</div>

<style>
    .editor-toolbar {
        display: flex;
        flex: none;
        align-items: center;
        min-width: 0;
        background: var(--editor-tabs-background, var(--muted));
    }
    .tabs {
        flex: 1;
        min-width: 0;
        overflow-x: auto;
    }
</style>
