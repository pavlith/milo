<script lang="ts">
    import { onMount, onDestroy, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Graph } from "@milo-platform/view/graph";
    import { useActions } from "@milo-platform/workbench/actions/context";
    import type { EditorRendererProps } from "@milo-platform/workbench/editors/registry";
    import { resourceURI } from "@milo-platform/plugin-ui/resource";
    import { language, t } from "$lib/i18n";
    import { nativePlugins } from "$lib/platform/plugins";
    import { pluginText } from "../plugins/localization";
    import { ResourcePreview } from "@milo-platform/view/resources";
    import { liveResourceLinks, previewResource, openResourceReference, type LiveResourcePresentation } from "@milo-platform/plugin-ui/integrations";
    import { knowledgeResources } from "./resources";
    import { KnowledgeGraph } from "../../../../bindings/github.com/pavlith/milo/desktop/host";
    import { graphNodes, graphEdges, parseGraph, graphNeighbors, type TypePresentation } from "./graph-data";
    import { openGraphID } from "./contributions";
    import { createGraphSession, type GraphSession } from "./graph-session";

    let { tab, context }: EditorRendererProps = $props();
    const session = (context.session as GraphSession | undefined) ?? createGraphSession();
    const actions = useActions();
    const resourceAPI = knowledgeResources(actions);
    const subscribe = liveResourceLinks(resourceAPI);
    const preview = (address: string, signal: AbortSignal) => previewResource(resourceAPI, address, signal);
    let live = $state.raw(new Map<string, LiveResourcePresentation>());
    let seed = $derived(tab.resource ?? "");
    let graph = $state.raw(session.graph);
    let presentation = $state.raw(session.presentation);
    let selectedNode = $state(session.selected);
    let graphVersion = $state(0);
    let busy = $state(false), failed = $state(false), opening = $state(false), openFailed = $state(false);
    let controller: AbortController | undefined;
    let navigation: AbortController | undefined;
    let nodes = $derived(graph ? graphNodes(graph, presentation, $language, live) : []);
    let edges = $derived(graph ? graphEdges(graph) : []);
    let selected = $derived(graph?.nodes.find(node => resourceURI(node.resource.ref) === selectedNode)?.resource);
    let selectedGraphNode = $derived(nodes.find(node => node.id === selectedNode));
    let selectedPresentation = $derived(live.get(selectedNode));
    $effect(() => {
        const snapshot = graph;
        live = new Map();
        if (!snapshot) return;
        const off = untrack(() => snapshot.nodes.map(({ resource }) => {
            const id = resourceURI(resource.ref);
            return subscribe(id, value => { live = new Map(live).set(id, value); });
        }));
        return () => { for (const stop of off) stop(); };
    });
    let neighbors = $derived(graph ? graphNeighbors(graph, selectedNode) : { incoming: [], outgoing: [] });

    function select(id: string) {
        if (opening || !nodes.some(node => node.id === id)) return;
        selectedNode = session.selected = id;
        openFailed = false;
    }

    async function loadGraph() {
        if (busy || opening || !seed) return;
        const request = new AbortController();
        const address = seed;
        controller = request;
        failed = false;
        busy = true;
        try {
            const data = await KnowledgeGraph(address, 2, "both", 64, 128).cancelOn(request.signal);
            const next = parseGraph(JSON.parse(data), address);
            if (request.signal.aborted) return;
            const types = new Map<string, TypePresentation>();
            try {
                const catalog = await nativePlugins.connect();
                const packages = await catalog.List().cancelOn(request.signal);
                for (const item of packages ?? []) {
                    if (item.state !== "active") continue;
                    for (const provider of item.manifest.capabilities?.provides ?? []) {
                        if (provider.id !== "milo.resource.references" || !provider.resourceType || !provider.presentation) continue;
                        const meta = provider.presentation;
                        types.set(item.id + "/" + provider.resourceType, { title: pluginText(item.dictionaries, meta.titleKey, meta.title), icon: meta.icon });
                    }
                }
            } catch { /* Optional presentation. */ }
            if (request.signal.aborted) return;
            graph = session.graph = next;
            presentation = session.presentation = types;
            selectedNode = session.selected = next.nodes.some(node => resourceURI(node.resource.ref) === selectedNode) ? selectedNode : address;
            graphVersion++;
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

    function focusGraph() {
        if (!selected || selectedPresentation?.status !== "available" || selectedNode === seed || opening || busy) return;
        void actions.invoke({ id: openGraphID, args: { resource: selectedNode } }, "milo.knowledge");
    }

    function cancel() {
        controller?.abort();
        controller = undefined;
        busy = false;
    }
    onMount(() => { if (!graph) void loadGraph(); });
    onDestroy(() => { cancel(); navigation?.abort(); });
</script>

<div class="graph-editor">
    <header>
        <div><h2>{$t("knowledge.graph")}</h2><p class="hint address">{seed}</p></div>
        <Button size="sm" variant="outline" disabled={busy || opening} onclick={() => void loadGraph()}>{$t("knowledge.graphRefresh")}</Button>
        {#if busy}<Button size="sm" variant="ghost" onclick={cancel}>{$t("system.cancel")}</Button>{/if}
    </header>
    <p class="hint">{$t("knowledge.graphScope")}</p>
    {#if busy}<p role="status">{$t("pane.loading")}</p>{/if}
    {#if failed}<p role="alert">{$t("knowledge.unavailable")}</p>{/if}
    {#if graph}
        <p class="hint">{nodes.length} {$t("knowledge.graphNodes")} · {edges.length} {$t("knowledge.graphEdges")}</p>
        {#if graph.truncated}<p role="status" class="hint">{$t("knowledge.graphTruncated")}</p>{/if}
        {#if graph.incomplete}<p role="status" class="hint">{$t("knowledge.graphIncomplete")}</p>{/if}
        <div class="workspace">
            <section class="canvas" aria-label={$t("knowledge.graph")}>
                {#key graphVersion}
                    <Graph {nodes} {edges} selected={selectedNode} onSelect={select} labels={{
                        canvas: $t("knowledge.graph"), zoomIn: $t("knowledge.zoomIn"), zoomOut: $t("knowledge.zoomOut"),
                        fit: $t("knowledge.fit"), pan: $t("knowledge.graphPan")
                    }} />
                {/key}
            </section>
            <aside aria-label={$t("knowledge.nodeInspector")}>
                <h3>{$t("knowledge.nodeInspector")}</h3>
                {#if selected && selectedGraphNode}
                    {#key selectedNode}
                        <div class="buttons">
                            <strong>{selectedGraphNode.label}</strong>
                            <ResourcePreview address={selectedNode} title={selectedGraphNode.label}
                                typeTitle={selectedGraphNode.detail} icon={selectedGraphNode.icon}
                                status={selectedPresentation?.status} revision={selectedPresentation?.revision}
                                locale={$language} load={preview} open={() => void openResource()} />
                        </div>
                    {/key}
                    <p class="hint">{selectedGraphNode.detail} · {selected.ref.owner}</p>
                    {#if selectedGraphNode.status}<p role="status" class="hint">{selectedGraphNode.status}</p>{/if}
                    <p class="hint address">{selectedNode}</p>
                    {#if selectedPresentation?.revision}<p class="hint address">{$t("knowledge.revision")}: {selectedPresentation.revision}</p>{/if}
                    <div class="buttons">
                        <Button size="sm" disabled={busy || opening || selectedPresentation?.status !== "available"} onclick={() => void openResource()}>{$t("knowledge.openResource")}</Button>
                        <Button size="sm" variant="outline" disabled={busy || opening || selectedNode === seed || selectedPresentation?.status !== "available"} onclick={focusGraph}>{$t("knowledge.focusGraph")}</Button>
                    </div>
                    {#if opening}<p role="status">{$t("pane.loading")}</p>{/if}
                    {#if openFailed}<p role="alert">{$t("knowledge.openFailed")}</p>{/if}
                    <p class="hint">{$t("knowledge.graphNeighborScope")}</p>
                    {#snippet links(title: string, items: typeof neighbors.incoming)}
                        <section class="relations">
                            <h4>{title} ({items.length})</h4>
                            {#if !items.length}<p class="hint">{$t("knowledge.graphNoNeighbors")}</p>{/if}
                            {#each items as item (JSON.stringify([item.id, item.kind]))}
                                <button type="button" class="neighbor" disabled={opening} onclick={() => select(item.id)}>
                                    <span>{nodes.find(node => node.id === item.id)?.label ?? item.title}</span><small class="hint">{item.kind}</small>
                                </button>
                            {/each}
                        </section>
                    {/snippet}
                    {@render links($t("knowledge.incoming"), neighbors.incoming)}
                    {@render links($t("knowledge.outgoing"), neighbors.outgoing)}
                {/if}
            </aside>
        </div>
    {/if}
</div>

<style>
    .graph-editor { height: 100%; min-width: 0; overflow: auto; display: grid; align-content: start; gap: var(--milo-space-2); padding: var(--milo-space-4); }
    header, .buttons { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-2); }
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
