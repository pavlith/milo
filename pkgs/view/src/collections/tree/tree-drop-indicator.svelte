<script lang="ts">
    import type { Snippet } from "svelte";
    import type { TreeDropZone } from "./drag-controller.ts";
    let { zone, dragging = false, children }: { zone?: TreeDropZone; dragging?: boolean; children: Snippet } = $props();
</script>

<div data-tree-drop={zone} data-tree-dragging={dragging || undefined}>{@render children()}</div>

<style>
    div {
        min-inline-size: 0;
        border-radius: var(--milo-radius-control);
    }
    [data-tree-dragging] {
        opacity: var(--milo-disabled-opacity);
    }
    [data-tree-drop="inside"] {
        outline: var(--milo-focus-width) solid var(--ring);
        outline-offset: -2px;
    }
    [data-tree-drop="before"] {
        box-shadow: inset 0 2px var(--ring);
    }
    [data-tree-drop="after"] {
        box-shadow: inset 0 -2px var(--ring);
    }
</style>
