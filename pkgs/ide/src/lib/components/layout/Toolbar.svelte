<script lang="ts">
    import type { Snippet } from 'svelte';
    import { Toolbar } from '@milo-platform/ui/toolbar';
    let {
        children,
        label,
        vertical = false,
    }: { children: Snippet; label: string; vertical?: boolean } = $props();
</script>

<Toolbar
    variant="chrome"
    keyboard
    orientation={vertical ? 'vertical' : 'horizontal'}
    aria-label={label}
    {children}
/>
