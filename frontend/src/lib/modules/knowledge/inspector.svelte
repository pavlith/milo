<script lang="ts">
    import { onDestroy } from "svelte";
    import { nativePlugins } from "$lib/platform/plugins";
    import { readRelationTypes, relationLabel, type RelationCatalog } from "./relation-presentation";
    import { Button } from "@milo-platform/ui/button";
    import { language, t } from "$lib/i18n";
    import { List, Query } from "../../../../bindings/github.com/pavlith/milo/services/search/workbench";
    import { resourceAddress } from "./discovery";
    import { useActions } from "@milo-platform/workbench/actions/context";
    import { openGlobalGraphID, openGraphID } from "./contributions";
    import { knowledgeRelations } from "./resources";
    import { KnowledgeInspect } from "../../../../bindings/github.com/pavlith/milo/desktop/host";

    import { parseResourceRef, resourceURI, type ResourceProjection as Resource } from "@milo-platform/plugin-ui/resource";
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

    let relationPresentation = $state.raw<RelationCatalog>(new Map());
    async function refreshPresentation(signal: AbortSignal) {
        try {
            const catalog = await nativePlugins.connect();
            signal.throwIfAborted();
            const packages = await catalog.List().cancelOn(signal);
            if (!signal.aborted) relationPresentation = readRelationTypes(packages ?? []);
        } catch { /* Optional metadata; retain canonical kinds on failure. */ }
    }
    const uri = resourceURI;
    const actions = useActions();
    function loadGraph() {
        const resource = address.trim();
        if (parseResourceRef(resource) && !busy && !searching)
            void actions.invoke({ id: openGraphID, args: { resource } }, "milo.knowledge");
    }

    async function inspect(includeRelations: boolean) {
        const selected = address.trim();
        if (!selected || busy) return;
        const request = new AbortController();
        controller = request;
        result = undefined;
        backlinks = undefined;
        failed = false;
        busy = true;
        try {
            const data = await KnowledgeInspect(selected, includeRelations).cancelOn(request.signal);
            if (!request.signal.aborted) result = JSON.parse(data) as Inspection;
            if (includeRelations) await refreshPresentation(request.signal);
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
        const selected = result.resource.ref;
        const previous = more ? backlinks : undefined;
        const request = new AbortController();
        controller = request;
        busy = true;
        failed = false;
        if (!more) backlinks = undefined;
        try {
            const response = await knowledgeRelations({ ref: selected, direction: "incoming", after: previous?.next ?? 0 }, request.signal);
            if (!request.signal.aborted) {
                const page: BacklinkPage = { items: response.items.map(item => ({ kind: item.relation.kind, resource: item.resource })),
                    next: response.next, incomplete: response.incomplete };
                const unique = new Map<string, Neighbor>();
                for (const edge of [...(previous?.items ?? []), ...page.items]) unique.set(edge.kind + ":" + uri(edge.resource.ref), edge);
                backlinks = { ...page, items: [...unique.values()], incomplete: page.incomplete || !!previous?.incomplete };
            }
            await refreshPresentation(request.signal);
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
    }

    onDestroy(() => { cancelSearch(); cancel(); });
</script>

<div class="knowledge-inspector">
    <p class="hint">{$t("knowledge.description")}</p>
    <Button size="sm" variant="outline" onclick={() => void actions.invoke({ id: openGlobalGraphID }, "milo.knowledge")}>{$t("knowledge.globalGraph")}</Button>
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
        <Button size="sm" variant="outline" disabled={busy || searching || !parseResourceRef(address.trim())} onclick={loadGraph}>{$t("knowledge.graph")}</Button>
        {#if busy}<Button size="sm" variant="ghost" onclick={cancel}>{$t("system.cancel")}</Button>{/if}
    </div>
    <p class="hint">{$t("knowledge.localScope")}</p>
    {#if busy}<p role="status">{$t("pane.loading")}</p>{/if}
    {#if failed}<p role="alert">{$t("knowledge.unavailable")}</p>{/if}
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
                        <span class="hint" title={edge.kind}>{relationLabel(relationPresentation, result.resource.ref.owner, edge.kind, "outgoing", $language)}</span>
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
                        <span class="hint" title={edge.kind}>{relationLabel(relationPresentation, edge.resource.ref.owner, edge.kind, "incoming", $language)}</span><span>{edge.resource.title}</span>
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
