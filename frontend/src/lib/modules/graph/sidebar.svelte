<script lang="ts">
    import { onDestroy, untrack } from "svelte";
    import { get } from "svelte/store";
    import { Network, Settings, GitFork } from "@lucide/svelte";
    import { PrimarySidebar, SidebarMenu, NavigationItem, SidebarSection, SidebarFeedback } from "@milo-platform/ui/sidebar/navigation";
    import { graphPreferences } from "./preferences";
    import { graphSettingsID } from "./contributions";
    import { nativePlugins } from "$lib/platform/plugins";
    import { readRelationTypes, relationLabel, type RelationCatalog } from "./relation-presentation";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { language, t } from "$lib/i18n";
    import { List, Query } from "../../../../bindings/github.com/pavlith/milo/services/search/workbench";
    import { resourceAddress } from "./discovery";
    import { useActions } from "@milo-platform/workbench/actions/context";
    import { graphNavigation } from "./navigation";
    import { loadResourceRelations } from "./resources";
    import { ResourceRelations, type RelationOptions } from "@milo-platform/view/resources";
    import { relatedDescription } from "./search-data";
    import { searchKnowledge } from "./search";
    import { KnowledgeInspect, KnowledgeIndexContent } from "../../../../bindings/github.com/pavlith/milo/desktop/host";

    import { parseResourceRef, resourceURI, type ResourceProjection as Resource } from "@milo-platform/plugin-ui/resource";
    type Inspection = {
        resource: Resource;
        relationsSupported: boolean;
        relationsLoaded: boolean;
        outgoing: { kind: string; resource: Resource }[];
    };
    type Match = { address: string; title: string; owner: string; snippet?: string };
    let search = $state("");
    let includeRelated = $state(untrack(() => get(graphPreferences).includeRelated));
    let searchOpen = $state(true);
    let resourceOpen = $state(true);
    let matches = $state.raw<Match[]>([]);
    let searched = $state(false);
    let searchIncomplete = $state(false);
    let searching = $state(false);
    let searchController: AbortController | undefined;
    let address = $state("");
    let result = $state.raw<Inspection>();
    let busy = $state(false);
    let failed = $state(false);
    let indexStatus = $state<"indexed" | "unsupported" | "failed">();
    let controller: AbortController | undefined;

    let relationPresentation = $state.raw<RelationCatalog>(new Map());
    let resourceIcons = $state.raw(new Map<string, string>());
    const actions = useActions();
    const graphRoute = graphNavigation(actions);
    let navigating = $state(false);
    let navigationFailed = $state(false);
    let navigation: AbortController | undefined;
    const relations: RelationOptions = {
        load: loadResourceRelations,
        label: (item, direction, locale) => relationLabel(relationPresentation, item.sourceOwner, item.kind, direction, locale),
        icon: item => resourceIcons.get(item.resourceType),
        open: target => { address = target; void inspect(false); },
        graph: graphRoute.local,
    };
    async function refreshPresentation(signal: AbortSignal) {
        try {
            const catalog = await nativePlugins.connect();
            signal.throwIfAborted();
            const packages = await catalog.List().cancelOn(signal);
            if (!signal.aborted) {
                relationPresentation = readRelationTypes(packages ?? []);
                const icons = new Map<string, string>();
                for (const item of packages ?? []) {
                    if (item.state !== "active") continue;
                    for (const provider of item.manifest.capabilities?.provides ?? []) {
                        if (provider.id === "milo.resource.references" && provider.resourceType && provider.presentation?.icon)
                            icons.set(item.id + "/" + provider.resourceType, provider.presentation.icon);
                    }
                }
                resourceIcons = icons;
            }
        } catch { /* Optional metadata; retain canonical kinds on failure. */ }
    }
    const uri = resourceURI;
    async function navigateGraph(resource?: string) {
        if (busy || searching || navigating) return;
        const request = new AbortController();
        navigation = request;
        navigating = true;
        navigationFailed = false;
        try {
            if (resource === undefined) await graphRoute.global(request.signal);
            else await graphRoute.local(resource, request.signal);
        } catch {
            if (!request.signal.aborted) navigationFailed = true;
        } finally {
            if (navigation === request) { navigation = undefined; navigating = false; }
        }
    }
    function loadGraph() {
        const resource = address.trim();
        if (parseResourceRef(resource)) void navigateGraph(resource);
    }

    async function inspect(includeRelations: boolean) {
        const selected = address.trim();
        if (!selected || busy) return;
        const request = new AbortController();
        controller = request;
        result = undefined;
        indexStatus = undefined;
        failed = false;
        busy = true;
        try {
            const data = await KnowledgeInspect(selected, includeRelations).cancelOn(request.signal);
            if (!request.signal.aborted) result = JSON.parse(data) as Inspection;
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

    async function indexContent() {
        const ref = result?.resource.ref;
        if (!ref || busy || searching) return;
        const request = new AbortController();
        controller = request;
        busy = true;
        indexStatus = undefined;
        try {
            const supported = await KnowledgeIndexContent(uri(ref)).cancelOn(request.signal);
            if (!request.signal.aborted) indexStatus = supported ? "indexed" : "unsupported";
        } catch {
            if (!request.signal.aborted) indexStatus = "failed";
        } finally {
            if (controller === request) { controller = undefined; busy = false; }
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
            const found = new Map<string, Match>();
            let incomplete = false;
            try {
                const indexed = await searchKnowledge(query, 25, request.signal, includeRelated);
                incomplete = indexed.incomplete || indexed.truncated;
                for (const hit of indexed.items) {
                    const ref = uri(hit.resource.ref);
                    found.set(ref, { address: ref, title: hit.resource.title, owner: hit.resource.ref.owner, snippet: relatedDescription(hit, indexed, $language) ?? hit.snippet });
                }
            } catch { incomplete = true; }
            request.signal.throwIfAborted();
            const providers = await List().cancelOn(request.signal).catch(() => { incomplete = true; return []; }) ?? [];
            const selected = providers.slice(0, 16);
            incomplete ||= providers.length > selected.length;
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

    onDestroy(() => { cancelSearch(); cancel(); navigation?.abort(); });
</script>

<PrimarySidebar aria-label={$t("knowledge.title")} class="graph-sidebar">
    <SidebarMenu>
        <li><NavigationItem label={$t("knowledge.globalGraph")} disabled={busy || searching || navigating} onclick={() => void navigateGraph()}>
            {#snippet icon()}<Network aria-hidden="true" />{/snippet}
        </NavigationItem></li>
        <li><NavigationItem label={$t("graph.settings")} onclick={() => void actions.invoke({ id: graphSettingsID }, "milo.graph")}>
            {#snippet icon()}<Settings aria-hidden="true" />{/snippet}
        </NavigationItem></li>
    </SidebarMenu>
    <SidebarSection label={$t("graph.explore")} expanded={searchOpen} toggle={() => { searchOpen = !searchOpen; }} />
    {#if searchOpen}
    <section>
        <label for="knowledge-search">{$t("knowledge.search")}</label>
        <Input id="knowledge-search" bind:value={search} disabled={searching || busy} maxlength={192} onkeydown={event => { if (event.key === "Enter") void discover(); }} />
        <label class="include-related"><Checkbox bind:checked={includeRelated} disabled={searching || busy} /> {$t("knowledge.includeRelated")}</label>
        <p class="hint">{$t("knowledge.graphSearchScope")}</p>
        <div class="buttons">
            <Button size="sm" disabled={searching || busy || !search.trim()} onclick={() => void discover()}>{$t("knowledge.find")}</Button>
            {#if searching}<Button size="sm" variant="ghost" onclick={cancelSearch}>{$t("system.cancel")}</Button>{/if}
        </div>
        {#if searching}<SidebarFeedback state="loading" message={$t("pane.loading")} />{:else if searched && !matches.length}<SidebarFeedback state="empty" message={$t("knowledge.noMatches")} />{/if}
        {#if searchIncomplete}<p class="hint">{$t("knowledge.partialSearch")}</p>{/if}
        <SidebarMenu>
            {#each matches as match (match.address)}
                <li><NavigationItem label={match.title} title={match.owner + " · " + (match.snippet || match.title)}
                    selected={address === match.address} disabled={busy || searching || navigating}
                    actionItems={[{ id: "inspect", label: $t("knowledge.inspect"), icon: GitFork, run: () => { address = match.address; resourceOpen = true; void inspect(false); } }]}
                    actionPolicy="hover-focus" onclick={() => { address = match.address; void navigateGraph(match.address); }}>
                    {#snippet icon()}<Network aria-hidden="true" />{/snippet}
                </NavigationItem></li>
            {/each}
        </SidebarMenu>
    </section>
    {/if}
    <SidebarSection label={$t("graph.resourceInspector")} expanded={resourceOpen} toggle={() => { resourceOpen = !resourceOpen; }} />
    {#if resourceOpen}
    <section>
    <label for="knowledge-address">{$t("knowledge.address")}</label>
    <Input id="knowledge-address" bind:value={address} disabled={busy || searching} placeholder="milo://owner/type/id" maxlength={419} />
    <div class="buttons">
        <Button size="sm" variant="outline" disabled={busy || searching || !address.trim()} onclick={() => void inspect(false)}>{$t("knowledge.inspect")}</Button>
        <Button size="sm" disabled={busy || searching || !address.trim()} onclick={() => void inspect(true)}>{$t("knowledge.refreshLinks")}</Button>
        <Button size="sm" variant="outline" disabled={busy || searching || navigating || !parseResourceRef(address.trim())} onclick={loadGraph}>{$t("knowledge.graph")}</Button>
        {#if busy}<Button size="sm" variant="ghost" onclick={cancel}>{$t("system.cancel")}</Button>{/if}
    </div>
    <p class="hint">{$t("knowledge.localScope")}</p>
    {#if busy}<LoadingState message={$t("pane.loading")} />{/if}
    {#if failed}<ErrorState message={$t("knowledge.unavailable")} />{/if}
    {#if navigationFailed}<ErrorState message={$t("knowledge.openFailed")} />{/if}
    {#if result}
        <section>
            <h3>{result.resource.title}</h3>
            <p class="hint address">{uri(result.resource.ref)}</p>
            {#if result.resource.revision}<p class="hint">{$t("knowledge.revision")}: {result.resource.revision}</p>{/if}
            <Button size="sm" variant="outline" disabled={busy || searching} onclick={() => void indexContent()}>{$t("knowledge.indexContent")}</Button>
            <p class="hint">{$t("knowledge.indexScope")}</p>
            {#if indexStatus}<p role="status" class="hint">{$t(indexStatus === "indexed" ? "knowledge.indexed" : indexStatus === "unsupported" ? "knowledge.indexUnsupported" : "knowledge.indexFailed")}</p>{/if}
        </section>
        {#if result.relationsLoaded}<p class="hint" role="status">{$t("knowledge.relationsRefreshed")}</p>{/if}
        <ResourceRelations address={uri(result.resource.ref)} revision={result.resource.revision} options={relations} locale={$language} disabled={busy || searching} />
    {/if}
    </section>
    {/if}
</PrimarySidebar>

<style>
    :global(.graph-sidebar) { min-width: 0; overflow: auto; flex: 1 1 0; }
    .hint { color: var(--muted-foreground); font-size: var(--milo-text-caption); }
    .include-related { display: flex; align-items: center; gap: var(--milo-space-2); }
    .address { overflow-wrap: anywhere; }
    .buttons { display: flex; flex-wrap: wrap; gap: var(--milo-space-2); }
    section { display: grid; gap: var(--milo-space-2); border-top: 1px solid var(--border); padding-top: var(--milo-space-3); min-width: 0; }
    h3 { font-weight: 600; overflow-wrap: anywhere; }
</style>
