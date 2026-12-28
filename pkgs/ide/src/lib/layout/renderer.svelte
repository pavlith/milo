<script lang="ts">
    import { tick, untrack, type Snippet } from 'svelte';
    import type { PaneGroup } from 'paneforge';
    import { ResizablePaneGroup, ResizablePane, ResizableHandle } from '@milo-platform/ui/resizable';
    import type { LayoutNode } from './model';
    import { panePercentages } from './sizing';
    import { paneOptions } from './projection';
    import Renderer from './renderer.svelte';

    let {
        node,
        renderRegion,
        registerGroup,
        onSizes,
        maximizedRegion,
        resizeLabel,
        onResetSplit,
    }: {
        node: LayoutNode;
        maximizedRegion?: string;
        resizeLabel?: string;
        onResetSplit?: (id: string) => void;
        renderRegion: Snippet<[string]>;
        onSizes?: (id: string, children: string[], sizes: number[], extent: number) => void;
        registerGroup: (id: string, group: PaneGroup, element: HTMLElement) => () => void;
    } = $props();

    function contains(node: LayoutNode, id: string): boolean {
        return (
            node.id === id ||
            (node.kind === 'split' && node.children.some((child) => contains(child, id)))
        );
    }
    const maximizedClass = (child: LayoutNode) =>
        maximizedRegion
            ? contains(child, maximizedRegion)
                ? 'ide-pane-maximized'
                : 'ide-pane-obscured'
            : undefined;
    const suppressed = (child: LayoutNode) => child.size.unit === 'percent' && child.size.value === 0;
    const instanceId = $props.id();
    let paneGroup = $state.raw<PaneGroup>();
    let element = $state.raw<HTMLElement | null>(null);
    let extent = $state(0);
    let reportPending = false;
    let alive = false;
    $effect(() => {
        alive = true;
        return () => {
            alive = false;
        };
    });
    function report() {
        if (reportPending) return;
        reportPending = true;
        void tick().then(() => {
            reportPending = false;
            if (alive && node.kind === 'split' && paneGroup && extent > 0) {
                const children = node.children.map((child) => child.id);
                const sizes = paneGroup.getLayout();
                const visible = children
                    .map((id, index) => ({
                        id,
                        size: sizes[index],
                        node: node.kind === 'split' ? node.children[index] : node,
                    }))
                    .filter((item) => !suppressed(item.node));
                if (children.length === sizes.length && !maximizedRegion)
                    onSizes?.(
                        node.id,
                        visible.map((item) => item.id),
                        visible.map((item) => item.size),
                        extent
                    );
            }
        });
    }
    $effect(() => {
        const ref = element;
        const direction = node.kind === 'split' ? node.direction : undefined;
        if (!ref || !direction) return;
        const measure = () => {
            extent = direction === 'horizontal' ? ref.clientWidth : ref.clientHeight;
        };
        measure();
        const observer = new ResizeObserver(measure);
        observer.observe(ref);
        return () => observer.disconnect();
    });
    $effect(() => {
        const group = paneGroup;
        if (!group || node.kind !== 'split' || extent <= 0) return;
        const sizes = panePercentages(node.children, extent);
        untrack(() => {
            const current = group.getLayout();
            if (current.length !== sizes.length) return;
            if (sizes.some((size, index) => Math.abs(size - current[index]) > 0.01))
                group.setLayout(sizes);
            report();
        });
    });
    // PaneForge's imperative setLayout changes reactive state without emitting onLayoutChange.
    $effect(() => {
        if (paneGroup) {
            paneGroup.getLayout();
            report();
        }
    });
    const sidebarsOpen = $derived(
        node.kind === 'split' &&
            ['primary-sidebar', 'secondary-sidebar'].every((id) =>
                node.children.some((child) => child.id === id && !suppressed(child))
            )
    );
    function syncDisplayedSizes() {
        if (!sidebarsOpen || !element || !paneGroup || node.kind !== 'split') return;
        const panes = Array.from(element.children).filter(
            (child): child is HTMLElement =>
                child instanceof HTMLElement && child.hasAttribute('data-layout-region')
        );
        if (panes.length !== node.children.length) return;
        const widths = panes.map((pane) => pane.getBoundingClientRect().width);
        const total = widths.reduce((a, b) => a + b, 0);
        if (!total) return;
        const sizes = widths.map((width) => (width / total) * 100);
        if (sizes.some((size, index) => Math.abs(size - paneGroup!.getLayout()[index]) > 0.1))
            paneGroup.setLayout(sizes);
    }
    const splitId = $derived(node.kind === 'split' ? node.id : undefined);

    $effect(() => {
        const id = splitId;
        const group = paneGroup;
        const ref = element;
        if (id !== undefined && group && ref) return registerGroup(id, group, ref);
    });
</script>

{#if node.kind === 'split'}
    <ResizablePaneGroup
        class="@container min-h-0 min-w-0"
        data-shell-sidebars-open={sidebarsOpen || undefined}
        keyboardResizeBy={2}
        direction={node.direction}
        bind:paneGroup
        bind:ref={element}
        onLayoutChange={report}
    >
        {#each node.children as child, index (child.id)}
            {#if index > 0 && !suppressed(child) && !suppressed(node.children[index - 1])}<ResizableHandle
                    class={maximizedRegion ? 'ide-pane-obscured' : 'z-10 hover:bg-ring'}
                    aria-label={resizeLabel}
                    onmousedowncapture={syncDisplayedSizes}
                    ontouchstartcapture={syncDisplayedSizes}
                    onkeydowncapture={(event) => {
                        if (event.key.startsWith('Arrow')) syncDisplayedSizes();
                    }}
                    ondblclick={() => onResetSplit?.(node.id)}
                />{/if}
            <ResizablePane
                id={instanceId + '-' + child.id}
                data-layout-region={child.id}
                class={suppressed(child) ? 'hidden' : maximizedClass(child)}
                inert={suppressed(child) || !!(maximizedRegion && !contains(child, maximizedRegion))}
                aria-hidden={suppressed(child) ||
                    !!(maximizedRegion && !contains(child, maximizedRegion)) ||
                    undefined}
                order={index + 1}
                {...paneOptions(child, node.children.length === 1, node.children.length)}
            >
                <Renderer
                    node={child}
                    {renderRegion}
                    {registerGroup}
                    {onSizes}
                    {maximizedRegion}
                    {resizeLabel}
                    {onResetSplit}
                />
            </ResizablePane>
        {/each}
    </ResizablePaneGroup>
{:else}
    {@render renderRegion(node.id)}
{/if}

<style>
    :global([data-shell-sidebars-open]) > :global([data-layout-region='primary-sidebar']),
    :global([data-shell-sidebars-open]) > :global([data-layout-region='secondary-sidebar']) {
        max-inline-size: max(12cqw, calc((100cqw - 362px) / 2));
    }
    :global(.ide-pane-obscured) {
        display: none !important;
    }
    :global(.ide-pane-maximized) {
        flex: 1 1 0% !important;
        min-width: 0 !important;
        min-height: 0 !important;
    }
</style>
