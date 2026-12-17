<script lang="ts">
    import type { Snippet } from 'svelte';
    let {
        children,
        label,
        vertical = false,
    }: { children: Snippet; label: string; vertical?: boolean } = $props();
    function navigate(event: KeyboardEvent) {
        const back = vertical ? 'ArrowUp' : 'ArrowLeft';
        const next = vertical ? 'ArrowDown' : 'ArrowRight';
        if (![back, next, 'Home', 'End'].includes(event.key)) return;
        const toolbar = event.currentTarget as HTMLElement;
        const items = Array.from(
            toolbar.querySelectorAll<HTMLElement>('button:enabled,a[href],[tabindex="0"]')
        );
        const current = items.indexOf(event.target as HTMLElement);
        if (current < 0) return;
        const index =
            event.key === 'Home'
                ? 0
                : event.key === 'End'
                  ? items.length - 1
                  : (current + items.length + (event.key === back ? -1 : 1)) % items.length;
        event.preventDefault();
        items[index]?.focus();
    }
</script>

<div
    class="flex items-center gap-1"
    class:flex-col={vertical}
    role="toolbar"
    tabindex="-1"
    aria-label={label}
    aria-orientation={vertical ? 'vertical' : 'horizontal'}
    onkeydown={navigate}
>
    {@render children()}
</div>
