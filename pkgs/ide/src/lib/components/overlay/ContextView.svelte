<script lang="ts">
    import { getRelativePosition, getPositionByPlacement, type IPosition } from '../../common/dom';
    import { tick, type Snippet } from 'svelte';
    let {
        children,
        onhide,
        shadowOutline = true,
    }: { children: Snippet; onhide?: () => void; shadowOutline?: boolean } = $props();
    let visible = $state(false);
    let x = $state(0),
        y = $state(0);
    let view = $state<HTMLDivElement>()!;
    let previous: HTMLElement | null = null;
    let content = $state.raw<Snippet>();
    let revision = 0;
    export function element() {
        return visible ? view : null;
    }
    export async function show(anchor: HTMLElement | IPosition, render?: Snippet) {
        const version = ++revision;
        content = render;
        if (!visible)
            previous = document.activeElement instanceof HTMLElement ? document.activeElement : null;
        const point =
            anchor instanceof HTMLElement
                ? getPositionByPlacement('bottom', anchor.getBoundingClientRect())
                : anchor;
        x = point.x;
        y = point.y;
        visible = true;
        await tick();
        if (!visible || version !== revision || !view) return;
        const position = getRelativePosition(view, point);
        x = Math.max(0, Math.min(position.x, innerWidth - view.offsetWidth));
        y = Math.max(0, Math.min(position.y, innerHeight - view.offsetHeight));
        view.focus();
    }
    export function hide(restore = true) {
        if (!visible) return;
        ++revision;
        visible = false;
        content = undefined;
        if (restore) previous?.focus();
        onhide?.();
    }
    function outside(event: PointerEvent) {
        if (visible && !event.composedPath().includes(view)) hide(false);
    }
</script>

<svelte:window
    onpointerdown={outside}
    onresize={() => hide(false)}
    onkeydown={(e) => {
        if (visible && e.key === 'Escape') hide();
    }}
/>
{#if visible}
    <div
        bind:this={view}
        tabindex="-1"
        role="dialog"
        class="fixed z-50 max-h-screen max-w-full overflow-auto rounded-md border border-border bg-popover text-popover-foreground"
        class:shadow-lg={shadowOutline}
        style:left={x + 'px'}
        style:top={y + 'px'}
    >
        {#if content}{@render content()}{:else}{@render children()}{/if}
    </div>
{/if}
