<script lang="ts">
    import { onMount, onDestroy, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Graph, type GraphCanvasState } from "@milo-platform/view/graph";
    import { useActions } from "@milo-platform/workbench/actions/context";
    import type { EditorRendererProps } from "@milo-platform/workbench/editors/registry";
    import { parseResourceRef, resourceURI } from "@milo-platform/plugin-ui/resource";
    import { readRelationTypes, relationLabel, type RelationCatalog } from "./relation-presentation";
    import { language, t } from "$lib/i18n";
    import { nativePlugins } from "$lib/platform/plugins";
    import { pluginName, pluginText } from "../plugins/localization";
    import { ResourcePreview, type RelationOptions } from "@milo-platform/view/resources";
    import { liveResourceLinks, previewResource, openResourceReference, type LiveResourcePresentation } from "@milo-platform/plugin-ui/integrations";
    import { knowledgeResources, loadResourceRelations } from "./resources";
    import { KnowledgeGlobalGraph, KnowledgeGraph } from "../../../../bindings/github.com/pavlith/milo/desktop/host";
    import { graphNodes, graphEdges, parseGraph, parseGlobalGraph, graphNeighbors, composeGraph, maxGlobalPageNodes, maxGlobalPageEdges, maxExpansions, maxLocalNodes, maxLocalEdges, type GraphDirection, type TypePresentation, type KnowledgeGraphResult } from "./graph-data";
    import GraphFilterMenu from "./graph-filter-menu.svelte";
    import { filterGraph, graphFilterOptions, pruneGraphFilters, type GraphFilters } from "./graph-filters";
    import { globalGraphEditorID, graphNavigation } from "./navigation";
    import { createGraphSession, type GraphSession } from "./graph-session";

    let { tab, context }: EditorRendererProps = $props();
    const session = untrack(() => (context.session as GraphSession | undefined) ?? createGraphSession());
    const actions = useActions();
    const graphRoute = graphNavigation(actions);
    const resourceAPI = knowledgeResources(actions);
    const subscribe = liveResourceLinks(resourceAPI);
    const preview = (address: string, signal?: AbortSignal) => previewResource(resourceAPI, address, signal ?? new AbortController().signal);
    let live = $state.raw(new Map<string, LiveResourcePresentation>());
    let global = $derived(tab.editorTypeId === globalGraphEditorID);
    let seed = $derived(tab.resource ?? "");
    let globalAfter = $state(session.globalAfter);
    let globalNext = $state(session.globalNext);
    let globalBack = $state.raw(session.globalBack);
    let canvasVersion = $state(0);
    let graph = $state.raw(session.graph);
    let presentation = $state.raw(session.presentation);
    let providers = $state.raw(session.providers);
    let relationPresentation = $state.raw(session.relationPresentation);
    const relations: RelationOptions = {
        load: loadResourceRelations,
        label: (item, direction, locale) => relationLabel(relationPresentation, item.sourceOwner, item.kind, direction, locale),
        icon: item => presentation.get(item.resourceType)?.icon,
        open: async (address, signal) => {
            const ref = parseResourceRef(address);
            if (!ref) throw Error("Invalid resource address");
            await openResourceReference(resourceAPI, ref, signal);
        },
        graph: graphRoute.local,
    };
    let filters = $state.raw(session.filters);
    let selectedNode = $state(session.selected);
    let depth = $state(session.depth);
    let direction = $state<GraphDirection>(session.direction);
    let appliedDepth = $state(session.depth);
    let appliedDirection = $state<GraphDirection>(session.direction);
    let settingsPending = $derived(depth !== appliedDepth || direction !== appliedDirection);
    let expansions = $state.raw(session.expansions);
    let back = $state.raw(session.back);
    let forward = $state.raw(session.forward);
    let expanded = $derived(expansions.has(selectedNode));
    let expansionLimit = $derived(expansions.size >= maxExpansions || (graph?.nodes.length ?? 0) >= maxLocalNodes || (graph?.edges.length ?? 0) >= maxLocalEdges);
    function saveCanvas(canvas: GraphCanvasState, version: number) { if (version === canvasVersion) session.canvas = canvas; }
    let busy = $state(false), failed = $state(false), opening = $state(false), openFailed = $state(false);
    let controller: AbortController | undefined;
    let navigation: AbortController | undefined;
    let nodes = $derived(graph ? graphNodes(graph, presentation, $language, live) : []);
    let options = $derived(graph ? graphFilterOptions(graph, presentation, providers, $language, live, relationPresentation) : { providers: [], types: [], relations: [] });
    let visibleGraph = $derived(graph ? filterGraph(graph, filters, live) : undefined);
    let visibleIDs = $derived(new Set(visibleGraph?.nodes.map(({ resource }) => resourceURI(resource.ref)) ?? []));
    let hiddenNodes = $derived(new Set(nodes.filter(node => !visibleIDs.has(node.id)).map(node => node.id)));
    let edges = $derived(visibleGraph ? graphEdges(visibleGraph, relationPresentation, $language) : []);
    let previousVisible = $derived(back.findLast(id => id !== selectedNode && visibleIDs.has(id)));
    let nextVisible = $derived(forward.findLast(id => id !== selectedNode && visibleIDs.has(id)));

    function changeFilters(next: GraphFilters) {
        if (busy || opening) return;
        filters = session.filters = next;
    }

    $effect(() => {
        const visible = visibleIDs, root = seed;
        if (!visible.has(selectedNode) && !busy && !opening) {
            selectedNode = session.selected = global ? (visible.values().next().value ?? "") : (visible.has(root) ? root : "");
            openFailed = false;
        }
    });
    let selected = $derived(graph?.nodes.find(node => resourceURI(node.resource.ref) === selectedNode)?.resource);
    let selectedGraphNode = $derived(nodes.find(node => node.id === selectedNode));
    let selectedPresentation = $derived(live.get(selectedNode));
    const subscriptions = new Map<string, () => void>();
    $effect(() => {
        const ids = new Set(graph?.nodes.map(({ resource }) => resourceURI(resource.ref)) ?? []);
        untrack(() => {
            const next = new Map(live);
            for (const [id, stop] of subscriptions) {
                if (ids.has(id)) continue;
                stop();
                subscriptions.delete(id);
                next.delete(id);
            }
            live = next;
            for (const id of ids) {
                if (subscriptions.has(id)) continue;
                subscriptions.set(id, subscribe(id, value => { live = new Map(live).set(id, value); }));
            }
        });
    });
    let neighbors = $derived(visibleGraph ? graphNeighbors(visibleGraph, selectedNode) : { incoming: [], outgoing: [] });

    function select(id: string, record = true) {
        if (busy || opening || id === selectedNode || !visibleIDs.has(id)) return;
        if (record) {
            back = session.back = [...back, selectedNode].filter(Boolean).slice(-64);
            forward = session.forward = [];
        }
        selectedNode = session.selected = id;
        openFailed = false;
    }

    function navigate(previous: boolean) {
        if (busy || opening) return;
        const stack = previous ? back : forward;
        const index = stack.findLastIndex(id => id !== selectedNode && visibleIDs.has(id));
        if (index < 0) return;
        const target = stack[index];
        if (previous) {
            back = session.back = stack.slice(0, index);
            forward = session.forward = [...forward, selectedNode].slice(-64);
        } else {
            forward = session.forward = stack.slice(0, index);
            back = session.back = [...back, selectedNode].slice(-64);
        }
        select(target, false);
    }

    function commitGraph(base: KnowledgeGraphResult, branches: ReadonlyMap<string, KnowledgeGraphResult>) {
        const next = composeGraph(base, branches);
        session.base = base;
        graph = session.graph = next.graph;
        expansions = session.expansions = next.expansions;
        filters = session.filters = pruneGraphFilters(filters, graphFilterOptions(next.graph, presentation, providers, $language, live, relationPresentation));
        const ids = new Set(next.graph.nodes.map(node => resourceURI(node.resource.ref)));
        if (!ids.has(selectedNode)) selectedNode = session.selected = resourceURI(base.seed);
        back = session.back = back.filter(id => ids.has(id));
        forward = session.forward = forward.filter(id => ids.has(id));
        while (back.at(-1) === selectedNode) back = session.back = back.slice(0, -1);
        while (forward.at(-1) === selectedNode) forward = session.forward = forward.slice(0, -1);
        openFailed = false;
    }

    async function expandSelected() {
        if (!session.base || !selected || busy || opening || settingsPending || expanded || expansionLimit ||
            selectedPresentation?.status !== "available") return;
        const anchor = selectedNode;
        const base = session.base;
        const request = new AbortController();
        controller = request;
        busy = true;
        failed = false;
        try {
            const data = await KnowledgeGraph(anchor, 1, appliedDirection, 64, 128).cancelOn(request.signal);
            const branch = parseGraph(JSON.parse(data), anchor);
            if (!request.signal.aborted) commitGraph(base, new Map(expansions).set(anchor, branch));
        } catch {
            if (!request.signal.aborted) failed = true;
        } finally {
            if (controller === request) { controller = undefined; busy = false; }
        }
    }

    function collapseSelected() {
        if (!session.base || busy || opening || !expanded) return;
        const branches = new Map(expansions);
        branches.delete(selectedNode);
        commitGraph(session.base, branches);
        failed = false;
    }

    async function loadGraph(after = globalAfter, history = globalBack) {
        if (busy || opening || (!global && !seed)) return;
        const request = new AbortController();
        const address = seed;
        const requestedDepth = depth, requestedDirection = direction;
        controller = request;
        failed = false;
        busy = true;
        try {
            const data = await (global ? KnowledgeGlobalGraph(after) :
                KnowledgeGraph(address, requestedDepth, requestedDirection, 64, 128)).cancelOn(request.signal);
            const raw: unknown = JSON.parse(data);
            const globalPage = global ? parseGlobalGraph(raw, after) : undefined;
            const next = globalPage ? undefined : parseGraph(raw, address);
            if (request.signal.aborted) return;
            const types = new Map<string, TypePresentation>();
            const owners = new Map<string, { en: string; ru?: string }>();
            let relations: RelationCatalog = new Map();
            try {
                const catalog = await nativePlugins.connect();
                const packages = await catalog.List().cancelOn(request.signal);
                relations = readRelationTypes(packages ?? []);
                for (const item of packages ?? []) {
                    if (item.state !== "active") continue;
                    owners.set(item.id, pluginName(item));
                    for (const provider of item.manifest.capabilities?.provides ?? []) {
                        if (provider.id !== "milo.resource.references" || !provider.resourceType || !provider.presentation) continue;
                        const meta = provider.presentation;
                        types.set(item.id + "/" + provider.resourceType, { title: pluginText(item.dictionaries, meta.titleKey, meta.title), icon: meta.icon });
                    }
                }
            } catch { /* Optional presentation. */ }
            if (request.signal.aborted) return;
            presentation = session.presentation = types;
            providers = session.providers = owners;
            relationPresentation = session.relationPresentation = relations;
            appliedDepth = session.depth = requestedDepth;
            appliedDirection = session.direction = requestedDirection;
            if (globalPage) {
                const changedPage = globalAfter !== after;
                graph = session.graph = globalPage.graph;
                globalAfter = session.globalAfter = after;
                globalNext = session.globalNext = globalPage.next;
                globalBack = session.globalBack = history;
                filters = session.filters = pruneGraphFilters(filters, graphFilterOptions(globalPage.graph, presentation, providers, $language, live, relationPresentation));
                if (changedPage) {
                    selectedNode = session.selected = "";
                    back = session.back = [];
                    forward = session.forward = [];
                    // The new page will fit on its next mount. The old canvas
                    // saves on destroy; ignore that snapshot during this reset.
                    session.canvas = undefined;
                    canvasVersion++;
                }
            } else if (next) commitGraph(next, new Map());
        } catch {
            if (!request.signal.aborted) failed = true;
        } finally {
            if (controller === request) { controller = undefined; busy = false; }
        }
    }

    async function openResource() {
        if (!selected || selectedPresentation?.status !== "available" || opening || busy) return;
        const request = new AbortController();
        navigation = request;
        const ref = selected.ref;
        opening = true;
        openFailed = false;
        try {
            await openResourceReference(resourceAPI, ref, request.signal);
        } catch {
            if (!request.signal.aborted) openFailed = true;
        } finally {
            if (navigation === request) { navigation = undefined; opening = false; }
        }
    }

    async function navigateGraph(address?: string) {
        if (busy || opening) return;
        const request = new AbortController();
        navigation = request;
        opening = true;
        openFailed = false;
        try {
            if (address === undefined) await graphRoute.global(request.signal);
            else await graphRoute.local(address, request.signal);
        } catch {
            if (!request.signal.aborted) openFailed = true;
        } finally {
            if (navigation === request) { navigation = undefined; opening = false; }
        }
    }

    function focusGraph() {
        if (!selected || selectedPresentation?.status !== "available" || selectedNode === seed || opening || busy) return;
        void navigateGraph(selectedNode);
    }

    function nextPage() {
        if (globalNext) void loadGraph(globalNext, [...globalBack, globalAfter].slice(-64));
    }
    function previousPage() {
        if (globalBack.length) void loadGraph(globalBack.at(-1)!, globalBack.slice(0, -1));
    }

    function cancel() {
        controller?.abort();
        controller = undefined;
        busy = false;
    }
    onMount(() => { if (!graph) void loadGraph(); });
    onDestroy(() => { cancel(); navigation?.abort(); for (const stop of subscriptions.values()) stop(); subscriptions.clear(); });
</script>

<div class="graph-editor">
    <header>
        <div><h2>{$t(global ? "knowledge.globalGraph" : "knowledge.graph")}</h2>{#if !global}<p class="hint address">{seed}</p>{/if}</div>
        {#if !global}<Button size="sm" variant="outline" disabled={busy || opening} onclick={() => void navigateGraph()}>{$t("knowledge.globalGraph")}</Button>{/if}
        <Button size="sm" variant="outline" disabled={busy || opening} onclick={() => void loadGraph()}>{$t("knowledge.graphRefresh")}</Button>
        {#if busy}<Button size="sm" variant="ghost" onclick={cancel}>{$t("system.cancel")}</Button>{/if}
    </header>
    <div class="query-controls">
        <Button size="sm" variant="outline" disabled={busy || opening || !previousVisible} onclick={() => navigate(true)}>{$t("knowledge.graphBack")}</Button>
        <Button size="sm" variant="outline" disabled={busy || opening || !nextVisible} onclick={() => navigate(false)}>{$t("knowledge.graphForward")}</Button>
        {#if global}
            <Button size="sm" variant="outline" disabled={busy || opening || !globalBack.length} onclick={previousPage}>{$t("knowledge.globalPrevious")}</Button>
            <Button size="sm" variant="outline" disabled={busy || opening || !globalNext} onclick={nextPage}>{$t("knowledge.globalNext")}</Button>
        {:else}
        <label>{$t("knowledge.graphDepth")}
            <select bind:value={depth} disabled={busy || opening}>
                {#each [1, 2, 3, 4] as hops}<option value={hops}>{hops}</option>{/each}
            </select>
        </label>
        <label>{$t("knowledge.graphDirection")}
            <select bind:value={direction} disabled={busy || opening}>
                <option value="both">{$t("knowledge.graphBoth")}</option>
                <option value="incoming">{$t("knowledge.incoming")}</option>
                <option value="outgoing">{$t("knowledge.outgoing")}</option>
            </select>
        </label>
        {/if}
        {#if graph}<GraphFilterMenu {filters} {options} {global} disabled={busy || opening} onChange={changeFilters} />{/if}
    </div>
    {#if !global && settingsPending}<p class="hint" role="status">{$t("knowledge.graphApplySettings")}</p>{/if}
    <p class="hint">{$t(global ? "knowledge.globalScope" : "knowledge.graphScope")}</p>
    {#if busy}<p role="status">{$t("pane.loading")}</p>{/if}
    {#if failed}<p role="alert">{$t("knowledge.unavailable")}</p>{/if}
    {#if openFailed}<p role="alert">{$t("knowledge.openFailed")}</p>{/if}
    {#if graph}
        <p class="hint">{visibleIDs.size}/{nodes.length} {$t("knowledge.graphNodes")} · {edges.length}/{graph.edges.length} {$t("knowledge.graphEdges")} · {$t("knowledge.filterLoadedLimits")}: {global ? maxGlobalPageNodes : maxLocalNodes}/{global ? maxGlobalPageEdges : maxLocalEdges}{#if !global} · {expansions.size}/{maxExpansions} {$t("knowledge.graphExpansions")}{/if}</p>
        {#if global && !nodes.length}<p role="status" class="hint">{$t("knowledge.globalEmpty")}</p>{/if}
        {#if global && globalNext}<p class="hint">{$t("knowledge.globalMore")}</p>{/if}
        {#if !global && expansionLimit}<p role="status" class="hint">{$t("knowledge.graphExpansionLimit")}</p>{/if}
        {#if graph.truncated}<p role="status" class="hint">{$t("knowledge.graphTruncated")}</p>{/if}
        {#if graph.incomplete}<p role="status" class="hint">{$t("knowledge.graphIncomplete")}</p>{/if}
        <div class="workspace">
            <section class="canvas" aria-label={$t("knowledge.graph")}>
                {#key canvasVersion}
                    {@const version = canvasVersion}
                    <Graph {nodes} {edges} {hiddenNodes} highlightSelected={filters.highlightSelected} selected={selectedNode} onSelect={select} initialState={session.canvas} onStateChange={(state) => saveCanvas(state, version)} labels={{
                        canvas: $t("knowledge.graph"), zoomIn: $t("knowledge.zoomIn"), zoomOut: $t("knowledge.zoomOut"),
                        fit: $t("knowledge.fit"), pan: $t("knowledge.graphPan")
                    }} />
                {/key}
            </section>
            <aside aria-label={$t("knowledge.nodeInspector")}>
                <h3>{$t("knowledge.nodeInspector")}</h3>
                {#if selected && selectedGraphNode && visibleIDs.has(selectedNode)}
                    {#key selectedNode}
                        <div class="buttons">
                            <strong>{selectedGraphNode.label}</strong>
                            <ResourcePreview address={selectedNode} title={selectedGraphNode.label}
                                typeTitle={selectedGraphNode.detail} icon={selectedGraphNode.icon}
                                status={selectedPresentation?.status} revision={selectedPresentation?.revision}
                                locale={$language} load={preview} open={() => void openResource()} {relations} />
                        </div>
                    {/key}
                    <p class="hint">{selectedGraphNode.detail} · {selected.ref.owner}</p>
                    {#if selectedGraphNode.status}<p role="status" class="hint">{selectedGraphNode.status}</p>{/if}
                    <p class="hint address">{selectedNode}</p>
                    {#if selectedPresentation?.revision}<p class="hint address">{$t("knowledge.revision")}: {selectedPresentation.revision}</p>{/if}
                    <div class="buttons">
                        <Button size="sm" disabled={busy || opening || selectedPresentation?.status !== "available"} onclick={() => void openResource()}>{$t("knowledge.openResource")}</Button>
                        <Button size="sm" variant="outline" disabled={busy || opening || selectedNode === seed || selectedPresentation?.status !== "available"} onclick={focusGraph}>{$t(global ? "knowledge.globalOpenLocal" : "knowledge.focusGraph")}</Button>
                        {#if global}
                            <!-- Global pages are independent bounded index windows. -->
                        {:else if expanded}
                            <Button size="sm" variant="outline" disabled={busy || opening} onclick={collapseSelected}>{$t("knowledge.graphCollapse")}</Button>
                        {:else}
                            <Button size="sm" variant="outline" disabled={busy || opening || settingsPending || expansionLimit || selectedPresentation?.status !== "available"} onclick={() => void expandSelected()}>{$t("knowledge.graphExpand")}</Button>
                        {/if}
                    </div>
                    {#if opening}<p role="status">{$t("pane.loading")}</p>{/if}
                    <p class="hint">{$t("knowledge.graphNeighborScope")}</p>
                    {#snippet links(title: string, items: typeof neighbors.incoming, direction: "incoming" | "outgoing")}
                        <section class="relations">
                            <h4>{title} ({items.length})</h4>
                            {#if !items.length}<p class="hint">{$t("knowledge.graphNoNeighbors")}</p>{/if}
                            {#each items as item (JSON.stringify([item.id, item.kind]))}
                                <button type="button" class="neighbor" disabled={busy || opening} onclick={() => select(item.id)}>
                                    <span>{nodes.find(node => node.id === item.id)?.label ?? item.title}</span><small class="hint" title={item.kind}>{relationLabel(relationPresentation,
                                        direction === "incoming" ? parseResourceRef(item.id)?.owner ?? "" : selected?.ref.owner ?? "",
                                        item.kind, direction, $language)}</small>
                                </button>
                            {/each}
                        </section>
                    {/snippet}
                    {@render links($t("knowledge.incoming"), neighbors.incoming, "incoming")}
                    {@render links($t("knowledge.outgoing"), neighbors.outgoing, "outgoing")}
                {/if}
            </aside>
        </div>
    {/if}
</div>

<style>
    .graph-editor { height: 100%; min-width: 0; overflow: auto; display: grid; align-content: start; gap: var(--milo-space-2); padding: var(--milo-space-4); }
    header, .buttons, .query-controls { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-2); }
    .query-controls label { display: flex; align-items: center; gap: var(--milo-space-2); }
    select { min-width: 0; max-width: 100%; padding: var(--milo-space-1) var(--milo-space-2); border: 1px solid var(--border); border-radius: var(--radius); background: var(--background); color: var(--foreground); }
    header > div { flex: 1; min-width: 0; }
    h2, h3, h4 { font-weight: 600; }
    .hint { color: var(--muted-foreground); font-size: var(--milo-text-caption); }
    .address { overflow-wrap: anywhere; }
    .workspace { display: flex; flex-wrap: wrap; align-items: start; gap: var(--milo-space-3); min-width: 0; }
    .canvas { flex: 1 1 420px; min-width: 0; }
    aside { flex: 1 1 230px; max-width: 340px; min-width: 0; display: grid; gap: var(--milo-space-2); padding: var(--milo-space-3); border: 1px solid var(--border); border-radius: var(--radius); overflow-wrap: anywhere; }
    .relations { display: grid; gap: var(--milo-space-1); border-top: 1px solid var(--border); padding-top: var(--milo-space-2); }
    .neighbor { display: grid; gap: var(--milo-space-1); text-align: start; border: 1px solid var(--border); padding: var(--milo-space-2); border-radius: var(--radius); overflow-wrap: anywhere; }
    .neighbor:hover { background: var(--accent); }
    .neighbor:focus-visible { outline: 2px solid var(--ring); }
</style>
