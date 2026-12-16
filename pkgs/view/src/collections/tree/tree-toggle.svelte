<script lang="ts">
    import Chevron from "@lucide/svelte/icons/chevron-right";
    import { Button } from "@milo-platform/ui/button";
    let { expanded, controls, label, toggle }: {
        expanded: boolean;
        controls: string;
        label: string;
        toggle: () => void;
    } = $props();
</script>

<Button variant="ghost" size="icon-xs" class="tree-disclosure" data-tree-toggle aria-expanded={expanded} aria-controls={controls}
    aria-label={label} title={label} onclick={toggle}>
    <span class="caret" class:expanded aria-hidden="true"><Chevron /></span>
</Button>

<style>
    /* Expanded is disclosure, not selection. Keep the caret neutral. */
    :global(.tree-disclosure[data-tree-toggle]) {
        inline-size: var(--milo-sidebar-disclosure-size);
        min-block-size: var(--milo-sidebar-disclosure-size);
        background: transparent;
        color: inherit;
    }
    :global(.tree-disclosure[data-tree-toggle]:hover:not(:disabled)) {
        background: color-mix(in srgb, currentColor 10%, transparent);
        color: inherit;
    }
    .caret { display: grid; place-items: center; transition: transform var(--milo-motion-normal) ease-out; }
    .caret.expanded { transform: rotate(90deg); }
    @media (prefers-reduced-motion: reduce) { .caret { transition: none; } }
</style>
