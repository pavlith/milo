<script module lang="ts">
    import type { Snippet } from 'svelte';
    export const DirectionKind = { vertical: 'vertical', horizontal: 'horizontal' } as const;
    export type DirectionKind = (typeof DirectionKind)[keyof typeof DirectionKind];
    export interface IScrollEvent {
        scrollTop: number;
        scrollLeft: number;
    }
    export interface IScrollRef {
        getScrollHeight: () => number;
        scrollTo: (offset: number) => void;
    }
    type Handler = (position: IScrollEvent, event: Event) => void;
    export interface IScrollbarProps {
        children: Snippet;
        direction?: 'horizontal' | 'vertical';
        inactiveHidden?: boolean;
        isShowShadow?: boolean;
        class?: string;
        style?: string;
        onScroll?: Handler;
        onScrollStart?: Handler;
        onScrollEnd?: Handler;
    }
</script>

<script lang="ts">
    import { Root } from '@milo-platform/ui/scroll-area';
    let {
        children,
        direction = 'vertical',
        inactiveHidden = true,
        isShowShadow = false,
        class: className = '',
        style,
        onScroll,
        onScrollStart,
        onScrollEnd,
    }: IScrollbarProps = $props();
    let viewport = $state<HTMLElement | null>(null);
    let offset = $state(0);
    export function getScrollHeight() {
        return (direction === 'vertical' ? viewport?.scrollHeight : viewport?.scrollWidth) ?? 0;
    }
    export function scrollTo(value: number) {
        viewport?.scrollTo(direction === 'vertical' ? { top: value } : { left: value });
    }
    $effect(() => {
        const node = viewport;
        if (!node) return;
        const vertical = direction === 'vertical';
        let timer: ReturnType<typeof setTimeout> | undefined;
        function scroll(event: Event) {
            const target = event.currentTarget as HTMLElement;
            const position = { scrollTop: target.scrollTop, scrollLeft: target.scrollLeft };
            offset = vertical ? position.scrollTop : position.scrollLeft;
            if (timer === undefined) onScrollStart?.(position, event);
            clearTimeout(timer);
            timer = setTimeout(() => {
                timer = undefined;
                onScrollEnd?.(position, event);
            }, 120);
            onScroll?.(position, event);
        }
        node.addEventListener('scroll', scroll);
        return () => {
            clearTimeout(timer);
            node.removeEventListener('scroll', scroll);
        };
    });
</script>

<Root
    bind:viewportRef={viewport}
    orientation={direction}
    type={inactiveHidden ? 'hover' : 'always'}
    class={className}
    {style}
>
    {@render children()}
    {#if isShowShadow && offset > 0}
        <div
            class="pointer-events-none absolute top-0 left-0 {direction === 'vertical'
                ? 'h-2 w-full bg-gradient-to-b'
                : 'w-2 h-full bg-gradient-to-r'} from-black/25 to-transparent"
        ></div>
    {/if}
</Root>
