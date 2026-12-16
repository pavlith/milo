<script lang="ts">
    import { onDestroy, untrack } from "svelte";
    import { useActions } from "@milo-platform/workbench/actions/context";
    import { ResourcePreview } from "@milo-platform/view/resources";
    import { liveResourceLinks, previewResource, openResourceReference, type LiveResourcePresentation } from "@milo-platform/plugin-ui/integrations";
    import { knowledgeResources } from "./resources";
    import { Button } from "@milo-platform/ui/button";
    import { language, t } from "$lib/i18n";
    import { List, Query } from "../../../../bindings/github.com/pavlith/milo/services/search/workbench";
    import { resourceAddress } from "./discovery";
    import { Graph } from "@milo-platform/view/graph";
    import { graphNodes, graphEdges, parseGraph, type KnowledgeGraphResult, type TypePresentation } from "./graph-data";
    import { nativePlugins } from "$lib/platform/plugins";
    import { pluginText } from "../plugins/localization";
    import { KnowledgeGraph, KnowledgeBacklinks, KnowledgeInspect } from "../../../../bindings/github.com/pavlith/milo/desktop/host";

    import { resourceURI, type ResourceProjection as Resource } from "@milo-platform/plugin-ui/resource";
    type Inspection = {
        resource: Resource;
        relationsSupported: boolean;
        relationsLoaded: boolean;
        outgoing: { kind: string; resource: Resource }[];
    };
    type Neighbor = Inspection["outgoing"][number];
    type BacklinkPage = { items: Neighbor[]; next: number; incomplete: boolean };
    type Match = { address: string; title: string; owner: string };
    let search = $state("");
    let matches = $state.raw<Match[]>([]);
    let searched = $state(false);
    let searchIncomplete = $state(false);
    let searching = $state(false);
    let searchController: AbortController | undefined;
    let backlinks = $state.raw<BacklinkPage>();
    let address = $state("");
    let result = $state.raw<Inspection>();
    let busy = $state(false);
    let failed = $state(false);
    let controller: AbortController | undefined;

    let graph = $state.raw<KnowledgeGraphResult>();
    let graphVersion = $state(0);
    let selectedNode = $state("");
    let graphPresentation = $state.raw(new Map<string, TypePresentation>());
    const resourceAPI = knowledgeResources(useActions());
    const subscribe = liveResourceLinks(resourceAPI);
    const preview = (address: string, signal: AbortSignal) => previewResource(resourceAPI, address, signal);
    let live = $state.raw(new Map<string, LiveResourcePresentation>());
    let nodes = $derived(graph ? graphNodes(graph, graphPresentation, $language, live) : []);
    let edges = $derived(graph ? graphEdges(graph) : []);
    let selected = $derived(graph?.nodes.find(node => uri(node.resource.ref) === selectedNode)?.resource);
    const uri = resourceURI;
    let selectedPresentation = $derived(live.get(selectedNode));
    let selectedGraphNode = $derived(nodes.find(node => node.id === selectedNode));
    let opening = $state(false);
    let openFailed = $state(false);
    let openController: AbortController | undefined;

    $effect(() => {
        const snapshot = graph;
        live = new Map();
        if (!snapshot) return;
        const off = untrack(() => snapshot.nodes.map(({ resource }) => {
            const id = uri(resource.ref);
            return subscribe(id, value => {
                live = new Map(live).set(id, value);
            });
        }));
        return () => { for (const stop of off) stop(); };
    });

    $effect(() => {
        void selected;
        opening = false;
        openFailed = false;
        return () => { openController?.abort(); openController = undefined; };
    });

    async function openSelected() {
        const resource = selected;
        if (!resource || selectedPresentation?.status !== "available" || opening) return;
        const request = new AbortController();
        openController = request;
        opening = true;
        openFailed = false;
        try {
            await openResourceReference(resourceAPI, resource.ref, request.signal);
        } catch {
            if (!request.signal.aborted) openFailed = true;
        } finally {
            if (openController === request) {
                openController = undefined;
                opening = false;
            }
        }
    }

    async function loadGraph() {
        const seed = address.trim();
        if (!seed || busy || searching) return;
        const request = new AbortController();
        controller = request;
        graph = undefined;
        selectedNode = "";
        result = undefined;
        backlinks = undefined;
        failed = false;
        busy = true;
        try {
            const data = await KnowledgeGraph(seed, 2, "both", 64, 128).cancelOn(request.signal);
            const next = parseGraph(JSON.parse(data), seed);
            if (request.signal.aborted) return;
            // Presentation is optional. Only public, manifest-owned labels and
            // icons are used; object titles always come from the graph query.
            const presentation = new Map<string, TypePresentation>();
            try {
                const catalog = await nativePlugins.connect();
                const packages = await catalog.List().cancelOn(request.signal);
                for (const item of packages ?? []) {
                    if (item.state !== "active") continue;
                    for (const provider of item.manifest.capabilities?.provides ?? []) {
                        if (provider.id !== "milo.resource.references" || !provider.resourceType || !provider.presentation) continue;
                        const meta = provider.presentation;
                        presentation.set(item.id + "/" + provider.resourceType, { title: pluginText(item.dictionaries, meta.titleKey, meta.title), icon: meta.icon });
                    }
                }
            } catch { /* Missing presentation does not invalidate live graph data. */ }
            if (!request.signal.aborted) {
                graphPresentation = presentation;
                graph = next;
                selectedNode = seed;
                graphVersion++;
            }
        } catch {
            if (!request.signal.aborted) failed = true;
        } finally {
            if (controller === request) {
                controller = undefined;
                busy = false;
            }
        }
    }

    async function inspect(includeRelations: boolean) {
        const selected = address.trim();
        if (!selected || busy) return;
        const request = new AbortController();
        controller = request;
        result = undefined;
        graph = undefined;
        backlinks = undefined;
        failed = false;
        busy = true;
        try {
            const data = await KnowledgeInspect(selected, includeRelations).cancelOn(request.signal);
            if (!request.signal.aborted) result = JSON.parse(data) as Inspection;
        } catch {
            if (!request.signal.aborted) failed = true;
        } finally {
            if (controller === request) {
                controller = undefined;
                busy = false;
            }
        }
    }

    async function discover() {
        const query = search.trim();
        if (!query || searching || busy) return;
        const request = new AbortController();
        searchController = request;
        searching = true;
        searched = false;
        searchIncomplete = false;
        matches = [];
        try {
            const providers = (await List().cancelOn(request.signal)) ?? [];
            const selected = providers.slice(0, 16);
            const found = new Map<string, Match>();
            let incomplete = providers.length > selected.length;
            // Keep at most four native search calls in flight.
            for (let i = 0; i < selected.length; i += 4) {
                request.signal.throwIfAborted();
                const replies = await Promise.allSettled(selected.slice(i, i + 4).map((provider) =>
                    Query(provider.id, query, 16).cancelOn(request.signal)));
                for (const reply of replies) {
                    if (reply.status === "rejected") { incomplete = true; continue; }
                    for (const item of reply.value ?? []) {
                        const ref = resourceAddress(item);
                        if (!ref || found.has(ref)) continue;
                        found.set(ref, { address: ref, title: $language === "ru" ? item.titleRU || item.title : item.title, owner: item.owner });
                    }
                }
            }
            if (!request.signal.aborted) {
                matches = [...found.values()].slice(0, 32);
                searchIncomplete = incomplete || found.size > 32;
                searched = true;
            }
        } catch {
            if (!request.signal.aborted) { searched = true; searchIncomplete = true; }
        } finally {
            if (searchController === request) {
                searchController = undefined;
                searching = false;
            }
        }
    }

    async function loadBacklinks(more = false) {
        if (!result || busy || searching) return;
        const selected = uri(result.resource.ref);
        const previous = more ? backlinks : undefined;
        const request = new AbortController();
        controller = request;
        busy = true;
        failed = false;
        backlinks = undefined;
        try {
            const data = await KnowledgeBacklinks(selected, previous?.next ?? 0).cancelOn(request.signal);
            if (!request.signal.aborted) {
                const page = JSON.parse(data) as BacklinkPage;
                const unique = new Map<string, Neighbor>();
                for (const edge of [...(previous?.items ?? []), ...page.items]) unique.set(edge.kind + ":" + uri(edge.resource.ref), edge);
                backlinks = { ...page, items: [...unique.values()], incomplete: page.incomplete || !!previous?.incomplete };
            }
        } catch {
            if (!request.signal.aborted) failed = true;
        } finally {
            if (controller === request) {
                controller = undefined;
                busy = false;
            }
        }
    }

    function cancelSearch() {
        searchController?.abort();
        searchController = undefined;
        searching = false;
    }

    function cancel() {
        controller?.abort();
        controller = undefined;
        busy = false;
        result = undefined;
        graph = undefined;
    }

    onDestroy(() => { openController?.abort(); cancelSearch(); cancel(); });
</script>

<div class="knowledge-inspector">
    <p class="hint">{$t("knowledge.description")}</p>
    <section>
        <label for="knowledge-search">{$t("knowledge.search")}</label>
        <input id="knowledge-search" bind:value={search} disabled={searching || busy} maxlength="192" />
        <div class="buttons">
            <Button size="sm" disabled={searching || busy || !search.trim()} onclick={() => void discover()}>{$t("knowledge.find")}</Button>
            {#if searching}<Button size="sm" variant="ghost" onclick={cancelSearch}>{$t("system.cancel")}</Button>{/if}
        </div>
        {#if searched && !matches.length}<p class="hint">{$t("knowledge.noMatches")}</p>{/if}
        {#if searchIncomplete}<p class="hint">{$t("knowledge.partialSearch")}</p>{/if}
        {#each matches as match (match.address)}
            <button type="button" class="edge" disabled={busy || searching} onclick={() => { address = match.address; void inspect(false); }}>
                <span>{match.title}</span><span class="hint">{match.owner}</span>
            </button>
        {/each}
    </section>
    <label for="knowledge-address">{$t("knowledge.address")}</label>
    <input id="knowledge-address" bind:value={address} disabled={busy || searching} placeholder="milo://owner/type/id" maxlength="419" />
    <div class="buttons">
        <Button size="sm" variant="outline" disabled={busy || searching || !address.trim()} onclick={() => void inspect(false)}>{$t("knowledge.inspect")}</Button>
        <Button size="sm" disabled={busy || searching || !address.trim()} onclick={() => void inspect(true)}>{$t("knowledge.refreshLinks")}</Button>
        <Button size="sm" variant="outline" disabled={busy || searching || !address.trim()} onclick={() => void loadGraph()}>{$t("knowledge.graph")}</Button>
        {#if busy}<Button size="sm" variant="ghost" onclick={cancel}>{$t("system.cancel")}</Button>{/if}
    </div>
    <p class="hint">{$t("knowledge.localScope")}</p>
    {#if busy}<p role="status">{$t("pane.loading")}</p>{/if}
    {#if failed}<p role="alert">{$t("knowledge.unavailable")}</p>{/if}
    {#if graph}
        <section class="graph-section">
            <h3>{$t("knowledge.graph")}</h3>
            <p class="hint">{$t("knowledge.graphScope")}</p>
            <p class="hint">{nodes.length} {$t("knowledge.graphNodes")} · {edges.length} {$t("knowledge.graphEdges")}</p>
            {#if graph.truncated}<p role="status" class="hint">{$t("knowledge.graphTruncated")}</p>{/if}
            {#if graph.incomplete}<p role="status" class="hint">{$t("knowledge.graphIncomplete")}</p>{/if}
            {#key graphVersion}
                <Graph {nodes} {edges} selected={selectedNode} onSelect={(id) => { selectedNode = id; }} labels={{
                    canvas: $t("knowledge.graph"), zoomIn: $t("knowledge.zoomIn"), zoomOut: $t("knowledge.zoomOut"),
                    fit: $t("knowledge.fit"), pan: $t("knowledge.graphPan")
                }} />
            {/key}
            {#if selected && selectedGraphNode}
                {#key selectedNode}
                    <div class="buttons">
                        <strong>{selectedGraphNode.label}</strong>
                        <ResourcePreview address={selectedNode} title={selectedGraphNode.label}
                            typeTitle={selectedGraphNode.detail} icon={selectedGraphNode.icon}
                            status={selectedPresentation?.status} revision={selectedPresentation?.revision}
                            locale={$language} load={preview} open={() => void openSelected()} />
                    </div>
                {/key}
                {#if selectedGraphNode.status}<p role="status" class="hint">{selectedGraphNode.status}</p>{/if}
                <p class="hint address">{selectedNode}</p>
                <div class="buttons">
                    <Button size="sm" disabled={opening || selectedPresentation?.status !== "available"} onclick={() => void openSelected()}>{$language === "ru" ? "Открыть ресурс" : "Open resource"}</Button>
                    <Button size="sm" variant="outline" disabled={busy || searching || !!selectedGraphNode.status} onclick={() => { if (selected) { address = uri(selected.ref); void inspect(false); } }} >{$t("knowledge.inspect")}</Button>
                </div>
                {#if openFailed}<p role="alert">{$t("knowledge.unavailable")}</p>{/if}
            {/if}
        </section>
    {/if}
    {#if result}
        <section>
            <h3>{result.resource.title}</h3>
            <p class="hint address">{uri(result.resource.ref)}</p>
            {#if result.resource.revision}<p class="hint">{$t("knowledge.revision")}: {result.resource.revision}</p>{/if}
        </section>
        <section>
            <h3>{$t("knowledge.outgoing")}</h3>
            {#if !result.relationsSupported}
                <p class="hint">{$t("knowledge.noProvider")}</p>
            {:else if !result.relationsLoaded}
                <p class="hint">{$t("knowledge.notLoaded")}</p>
            {:else if result.outgoing.length === 0}
                <p class="hint">{$t("knowledge.empty")}</p>
            {:else}
                {#each result.outgoing as edge (edge.kind + ":" + uri(edge.resource.ref))}
                    <button class="edge" type="button" disabled={busy || searching} onclick={() => { address = uri(edge.resource.ref); void inspect(false); }}>
                        <span class="hint">{edge.kind}</span>
                        <span>{edge.resource.title}</span>
                        <span class="hint address">{uri(edge.resource.ref)}</span>
                    </button>
                {/each}
            {/if}
        </section>
        <section>
            <h3>{$t("knowledge.backlinks")}</h3>
            <p class="hint">{$t("knowledge.backlinkScope")}</p>
            <Button size="sm" variant="outline" disabled={busy || searching} onclick={() => void loadBacklinks()}>{$t("knowledge.verifyBacklinks")}</Button>
            {#if backlinks}
                {#if backlinks.incomplete}<p class="hint">{$t("knowledge.partialBacklinks")}</p>{/if}
                {#if !backlinks.items.length}<p class="hint">{$t("knowledge.noBacklinks")}</p>{/if}
                {#each backlinks.items as edge (edge.kind + ":" + uri(edge.resource.ref))}
                    <button class="edge" type="button" disabled={busy || searching} onclick={() => { address = uri(edge.resource.ref); void inspect(false); }}>
                        <span class="hint">{edge.kind}</span><span>{edge.resource.title}</span>
                        <span class="hint address">{uri(edge.resource.ref)}</span>
                    </button>
                {/each}
                {#if backlinks.next && backlinks.items.length < 64}
                    <Button size="sm" variant="outline" disabled={busy || searching} onclick={() => void loadBacklinks(true)}>{$t("knowledge.moreBacklinks")}</Button>
                {/if}
            {/if}
        </section>
    {/if}
</div>

<style>
    .knowledge-inspector { display: grid; align-content: start; gap: var(--milo-space-3); padding: var(--milo-space-4); overflow: auto; min-width: 0; height: 100%; }
    .hint { color: var(--muted-foreground); font-size: var(--milo-text-caption); }
    .address { overflow-wrap: anywhere; }
    .buttons { display: flex; flex-wrap: wrap; gap: var(--milo-space-2); }
    input { width: 100%; min-width: 0; border: 1px solid var(--border); background: var(--background); color: var(--foreground); padding: var(--milo-space-2); border-radius: var(--radius); }
    section { display: grid; gap: var(--milo-space-2); border-top: 1px solid var(--border); padding-top: var(--milo-space-3); min-width: 0; }
    h3 { font-weight: 600; overflow-wrap: anywhere; }
    .edge { display: grid; text-align: start; gap: var(--milo-space-1); border: 1px solid var(--border); padding: var(--milo-space-2); border-radius: var(--radius); min-width: 0; overflow-wrap: anywhere; }
    .edge:hover { background: var(--accent); }
    .edge:focus-visible { outline: 2px solid var(--ring); }
</style>
