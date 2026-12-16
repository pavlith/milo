<script lang="ts">
    import { onMount, onDestroy, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { resourceIcon } from "../resources/icons";
    import { extendGraphPositions, edgeEndpoints, groupColor, nodeWidth, nodeHeight } from "./layout";
    import { fitViewport, zoomAt, type GraphViewport } from "./viewport";
    import type { GraphNode, GraphEdge, GraphLabels, GraphPoint, GraphCanvasState } from "./types";

    let { nodes, edges, labels, selected = "", onSelect, initialState, onStateChange, hiddenNodes, highlightSelected = false }: {
        nodes: readonly GraphNode[];
        edges: readonly GraphEdge[];
        labels: GraphLabels;
        selected?: string;
        onSelect: (id: string) => void;
        initialState?: GraphCanvasState;
        onStateChange?: (state: GraphCanvasState) => void;
        hiddenNodes?: ReadonlySet<string>;
        highlightSelected?: boolean;
    } = $props();

    const graphID = $props.id();
    const arrow = graphID + "-arrow";
    let surface: HTMLDivElement;
    const restored = untrack(() => initialState);
    let positions = $state.raw(extendGraphPositions(untrack(() => nodes), restored?.positions ?? Object.create(null)));
    let view = $state.raw<GraphViewport>(restored?.viewport ?? { x: 0, y: 0, scale: 1 });
    $effect(() => {
        const current = nodes;
        positions = extendGraphPositions(current, untrack(() => positions));
    });
    let moving = $state(false);
    let suppressClick = false;
    let gesture: { pointer: number; x: number; y: number; origin: GraphPoint; node?: string; target: HTMLElement; moved: boolean } | undefined;

    function point(id: string) {
        return Object.hasOwn(positions, id) ? positions[id] : undefined;
    }
    let displayedNodes = $derived(nodes.filter(node => !hiddenNodes?.has(node.id)));
    let highlighted = $derived(new Set([selected, ...edges.filter(edge => edge.source === selected || edge.target === selected).flatMap(edge => [edge.source, edge.target])]));
    let visibleEdges = $derived(edges.flatMap(edge => {
        if (hiddenNodes?.has(edge.source) || hiddenNodes?.has(edge.target)) return [];
        const from = point(edge.source), to = point(edge.target);
        return from && to ? [{ ...edge, ...edgeEndpoints(from, to) }] : [];
    }));

    function fit() {
        if (!surface) return;
        const points = displayedNodes.flatMap(node => { const p = point(node.id); return p ? [p] : []; });
        const left = Math.min(0, ...points.map(p => p.x - 24));
        const top = Math.min(0, ...points.map(p => p.y - 24));
        const right = Math.max(1, ...points.map(p => p.x + nodeWidth + 24));
        const bottom = Math.max(1, ...points.map(p => p.y + nodeHeight + 24));
        const next = fitViewport(surface.clientWidth, surface.clientHeight, right - left, bottom - top);
        view = { ...next, x: next.x - left * next.scale, y: next.y - top * next.scale };
    }
    function zoom(factor: number) {
        if (surface) view = zoomAt(view, { x: surface.clientWidth / 2, y: surface.clientHeight / 2 }, factor);
    }
    function wheel(event: WheelEvent) {
        event.preventDefault();
        const rect = surface.getBoundingClientRect();
        view = zoomAt(view, { x: event.clientX - rect.left, y: event.clientY - rect.top }, Math.exp(-Math.max(-100, Math.min(100, event.deltaY)) / 250));
    }
    function begin(event: PointerEvent, node?: string) {
        if (event.button !== 0 || gesture || !event.isPrimary) return;
        const origin = node ? point(node) : view;
        if (!origin) return;
        const target = event.currentTarget as HTMLElement;
        gesture = { pointer: event.pointerId, x: event.clientX, y: event.clientY, origin, node, target, moved: false };
        suppressClick = false;
        target.setPointerCapture(event.pointerId);
        if (node) event.stopPropagation();
    }
    function move(event: PointerEvent) {
        const g = gesture;
        if (!g || g.pointer !== event.pointerId) return;
        const dx = event.clientX - g.x, dy = event.clientY - g.y;
        if (!g.moved && Math.hypot(dx, dy) < 4) return;
        g.moved = true;
        moving = true;
        if (g.node) {
            positions = { ...positions, [g.node]: { x: g.origin.x + dx / view.scale, y: g.origin.y + dy / view.scale } };
        } else {
            view = { ...view, x: g.origin.x + dx, y: g.origin.y + dy };
        }
    }
    function end(event: PointerEvent) {
        const g = gesture;
        if (!g || g.pointer !== event.pointerId) return;
        gesture = undefined;
        moving = false;
        suppressClick = g.moved;
        if (g.target.hasPointerCapture(g.pointer)) g.target.releasePointerCapture(g.pointer);
    }
    function select(event: MouseEvent, id: string) {
        if (event.detail === 0 || !suppressClick) onSelect(id);
        suppressClick = false;
    }
    onMount(() => {
        // Fit only on the first measurable mount. Expansion and pane resizing
        // must not steal the user's viewport; the Fit command remains explicit.
        let fitted = !!restored;
        const firstFit = () => {
            if (!fitted && surface.clientWidth && surface.clientHeight) { fitted = true; fit(); }
        };
        firstFit();
        const observer = new ResizeObserver(firstFit);
        observer.observe(surface);
        surface.addEventListener("wheel", wheel, { passive: false });
        return () => { observer.disconnect(); surface.removeEventListener("wheel", wheel); };
    });
    onDestroy(() => onStateChange?.({ positions, viewport: view }));
</script>

<div class="graph">
    <div class="controls">
        <Button size="sm" variant="outline" aria-label={labels.zoomOut} title={labels.zoomOut} onclick={() => zoom(1 / 1.3)}>−</Button>
        <span class="scale">{Math.round(view.scale * 100)}%</span>
        <Button size="sm" variant="outline" aria-label={labels.zoomIn} title={labels.zoomIn} onclick={() => zoom(1.3)}>+</Button>
        <Button size="sm" variant="outline" onclick={fit}>{labels.fit}</Button>
    </div>
    <div class="surface" class:moving bind:this={surface} role="group" aria-label={labels.canvas}
        onpointerdown={(event) => begin(event)} onpointermove={move} onpointerup={end} onpointercancel={end} onlostpointercapture={end}>
        <div class="plane" style:transform={`translate(${view.x}px, ${view.y}px) scale(${view.scale})`}>
            <svg class="edges" aria-hidden="true" width="1" height="1">
                <defs><marker id={arrow} markerWidth="7" markerHeight="7" refX="7" refY="3" orient="auto" markerUnits="strokeWidth"><path d="M0,0 L7,3 L0,6 Z" fill="currentColor" /></marker></defs>
                {#each visibleEdges as edge (JSON.stringify([edge.source,edge.target,edge.kind]))}
                    <line class:dimmed={highlightSelected && !!selected && edge.source !== selected && edge.target !== selected} class:emphasized={highlightSelected && !!selected && (edge.source === selected || edge.target === selected)} x1={edge.start.x} y1={edge.start.y} x2={edge.end.x} y2={edge.end.y} marker-end={`url(#${arrow})`}><title>{edge.label ?? edge.kind}</title></line>
                {/each}
            </svg>
            {#each displayedNodes as node (node.id)}
                {@const p = point(node.id)}
                {@const Icon = resourceIcon(node.icon)}
                {#if p}
                    <button type="button" class="node" class:chosen={selected === node.id} class:seed={node.depth === 0} class:unavailable={!!node.status} class:dimmed={highlightSelected && !!selected && !highlighted.has(node.id)}
                        style:left={p.x + "px"} style:top={p.y + "px"} style:width={nodeWidth + "px"} style:height={nodeHeight + "px"}
                        style:--node-color={`var(--chart-${groupColor(node.group)}, var(--primary))`}
                        aria-pressed={selected === node.id} title={[node.label, node.detail, node.status].filter(Boolean).join(" · ")}
                        onpointerdown={(event) => begin(event, node.id)} onclick={(event) => select(event,node.id)}>
                        <Icon aria-hidden="true" /><span><strong>{node.label}</strong>{#if node.status || node.detail}<small>{node.status || node.detail}</small>{/if}</span>
                    </button>
                {/if}
            {/each}
        </div>
    </div>
    <small class="hint">{labels.pan}</small>
</div>

<style>
    .graph { min-width: 0; display: grid; gap: var(--milo-space-2); }
    .controls { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-2); }
    .scale, .hint { color: var(--muted-foreground); font-size: var(--milo-text-caption); }
    .surface { position: relative; overflow: hidden; min-height: 360px; height: min(52vh, 560px); border: 1px solid var(--border); border-radius: var(--radius); background: var(--background); touch-action: none; cursor: grab; }
    .surface.moving, .surface.moving .node { cursor: grabbing; }
    .plane { position: absolute; inset: 0 auto auto 0; transform-origin: 0 0; width: 0; height: 0; }
    .edges { position: absolute; overflow: visible; pointer-events: none; color: var(--muted-foreground); }
    line { stroke: currentColor; stroke-width: 1.5; opacity: .8; }
    line.dimmed, .node.dimmed { opacity: .3; }
    line.emphasized { stroke-width: 2.5; opacity: 1; }
    .node.dimmed:focus-visible, .node.dimmed:hover { opacity: 1; }
    .node { position: absolute; display: flex; align-items: center; gap: 7px; padding: 8px; text-align: start; border: 1px solid var(--border); border-inline-start: 4px solid var(--node-color); border-radius: var(--radius); background: var(--card); color: var(--card-foreground); cursor: grab; user-select: none; }
    .node :global(svg) { width: 16px; height: 16px; flex: none; color: var(--node-color); }
    .node span { display: grid; min-width: 0; gap: 2px; }
    .node strong, .node small { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 12px; }
    .node small { color: var(--muted-foreground); font-size: 10px; }
    .node.seed { border-color: var(--node-color); }
    .node.unavailable { border-style: dashed; color: var(--muted-foreground); }
    .node.chosen, .node:focus-visible { outline: 2px solid var(--ring); outline-offset: 2px; }
</style>
