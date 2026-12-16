<script lang="ts">
    import { tick } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { ResourceLink, ResourcePreview } from "@milo-platform/view/resources";
    import { resourceURI } from "@milo-platform/plugin-ui/resource";
    import { language, t } from "$lib/i18n";
    import { fragmentNavigationAddress, receiptSourceGroups, type ContextReceipt } from "./context-receipt";
    import { contextBudget } from "./context-budget";

    let { receipt, disabled = false, selection, open, graph }: {
        receipt: ContextReceipt; disabled?: boolean; selection?: { key: string };
        open: (address: string) => void; graph: (address: string) => void;
    } = $props();
    let expanded = $state(false);
    let section: HTMLElement;
    const groups = $derived(receiptSourceGroups(receipt));
    const names = $derived(new Map(groups.map(({resource, address}) => [address, resource.title])));
    $effect(() => {
        const selected = selection;
        if (!selected || !groups.some(group => group.passages.some(p => p.key === selected.key))) return;
        expanded = true;
        let cancelled = false;
        void tick().then(() => {
            if (cancelled) return;
            const target = Array.from(section?.querySelectorAll<HTMLElement>("[data-fragment]") ?? [])
                .find(item => item.dataset.fragment === selected.key);
            target?.focus({ preventScroll: true });
            target?.scrollIntoView({ block: "nearest" });
        });
        return () => { cancelled = true; };
    });
</script>

<section bind:this={section} class="context" aria-label={$t("agent.contextInspector")}>
    <Button size="sm" variant="outline" aria-expanded={expanded} onclick={() => expanded = !expanded}>
        {$t("agent.contextInspector")} · {receipt.graph.nodes.length} / {receipt.graph.edges.length}
    </Button>
    {#if expanded}
        <p class="hint">{$t("agent.contextSent")}</p>
        <p class="hint">{$t("agent.contextHistorical")}</p>
        <dl>
            <dt>{$t("agent.contextResources")}</dt><dd>{receipt.graph.nodes.length} / {contextBudget.resources}</dd>
            <dt>{$t("agent.contextRelations")}</dt><dd>{receipt.graph.edges.length} / {contextBudget.relations}</dd>
            <dt>{$t("agent.contextBytes")}</dt><dd>{receipt.bytes} / {contextBudget.bytes}</dd>
            <dt>{$t("agent.contextTokens")}</dt><dd>≈ {receipt.estimatedTokens} / {contextBudget.estimatedTokens}</dd>
            <dt>{$t("agent.contentExcerpts")}</dt><dd>{receipt.content?.fragments.length ?? 0} / {contextBudget.fragments}</dd>
            <dt>{$t("agent.contextProviderCalls")}</dt><dd>{receipt.budget.providerCalls} / {contextBudget.providerCalls}</dd>
            <dt>{$t("agent.contextContentReads")}</dt><dd>{receipt.budget.contentReads} / {contextBudget.contentSources}</dd>
            <dt>{$t("agent.contextElapsed")}</dt><dd>{receipt.budget.elapsedMillis} / {contextBudget.retrievalMillis}</dd>
            <dt>{$t("agent.contextDistance")}</dt><dd>{Math.max(0, ...groups.map(group => group.depth))} / {contextBudget.depth}</dd>
        </dl>
        {#if receipt.graph.truncated || receipt.content?.truncated}<p class="hint" role="status">{$t("knowledge.graphTruncated")}</p>{/if}
        {#if receipt.graph.incomplete || receipt.content?.incomplete}<p class="hint" role="status">{$t("knowledge.graphIncomplete")}</p>{/if}
        {#if receipt.graph.incomingIndexed}<p class="hint">{$t("agent.contextIndexed")}</p>{/if}
        <h4>{$t("agent.contextSources")}</h4>
        <ul>
            {#each groups as group (group.address)}
                <li class="source">
                    <div class="source-heading">
                        <ResourceLink label={group.resource.title} address={group.address} {disabled} locale={$language} open={() => open(group.address)} />
                        <ResourcePreview address={group.address} title={group.resource.title} revision={group.resource.revision}
                            status="available" locale={$language} />
                    </div>
                    <small>{group.address} · {$t("knowledge.revision")}: {group.resource.revision || "—"}</small>
                    <small>{group.depth === 0 ? $t("agent.contextSeed") : $t("agent.contextDistance") + " " + group.depth}</small>
                    {#if group.passages.length}
                        <h4>{$t("agent.contentExcerpts")} · {group.passages.length}</h4>
                        <ul>
                            {#each group.passages as passage (passage.key)}
                                {@const excerpt = passage.excerpt}
                                {@const target = fragmentNavigationAddress(receipt, excerpt)}
                                <li class="passage" class:selected={selection?.key === passage.key} data-fragment={passage.key} tabindex="-1">
                                    <small>{passage.key} · {$t("knowledge.revision")}: {excerpt.revision}{excerpt.partial ? " · " + $t("agent.contentPartial") : ""}</small>
                                    <small>{$t("agent.contextDeliveryOrder")}: {passage.order}{excerpt.position !== undefined ? " · " + $t("agent.contextPosition") + ": " + excerpt.position : ""}</small>
                                    {#if excerpt.heading}<strong>{excerpt.heading}</strong>{/if}
                                    <p class="whitespace-pre-wrap wrap-anywhere">{excerpt.text}</p>
                                    <ResourceLink label={$t("agent.contextOpenCurrent")} address={target} {disabled} locale={$language} open={() => open(target)} />
                                    {#if excerpt.dependencies?.length}
                                        <small>{$t("agent.contentDependencies")}</small>
                                        <ul>
                                            {#each excerpt.dependencies as dependency (resourceURI(dependency.ref))}
                                                {@const dependencyAddress = resourceURI(dependency.ref)}
                                                <li>
                                                    <ResourceLink label={names.get(dependencyAddress) || dependencyAddress} address={dependencyAddress}
                                                        {disabled} locale={$language} open={() => open(dependencyAddress)} />
                                                    <small>{dependencyAddress} · {$t("knowledge.revision")}: {dependency.revision}</small>
                                                </li>
                                            {/each}
                                        </ul>
                                    {/if}
                                </li>
                            {/each}
                        </ul>
                    {/if}
                </li>
            {/each}
        </ul>
        {#if receipt.graph.edges.length}
            <h4>{$t("agent.contextRelations")}</h4>
            <ul>
                {#each receipt.graph.edges as edge (JSON.stringify(edge))}
                    <li>{names.get(resourceURI(edge.source))} → {edge.kind} → {names.get(resourceURI(edge.target))}</li>
                {/each}
            </ul>
        {/if}
        <Button size="sm" variant="outline" {disabled} onclick={() => graph(resourceURI(receipt.graph.seed))}>
            {$t("agent.contextLiveGraph")}
        </Button>
    {/if}
</section>

<style>
    .context { border: 1px solid var(--border); border-radius: var(--radius); padding: var(--milo-space-2); display: grid; gap: var(--milo-space-2); overflow-wrap: anywhere; }
    dl { display: grid; grid-template-columns: 1fr auto; gap: var(--milo-space-1) var(--milo-space-2); }
    dd { margin: 0; }
    h4 { font-weight: 600; }
    ul { display: grid; gap: var(--milo-space-2); }
    li { display: grid; gap: var(--milo-space-1); }
    .source-heading { display: flex; align-items: center; flex-wrap: wrap; gap: var(--milo-space-1); }
    .source, .passage { border-top: 1px solid var(--border); padding-top: var(--milo-space-2); }
    .passage { padding: var(--milo-space-2); border-radius: var(--radius); }
    .passage.selected, .passage:focus-visible { outline: 2px solid var(--ring); }
    small, .hint, dt { color: var(--muted-foreground); }
</style>
