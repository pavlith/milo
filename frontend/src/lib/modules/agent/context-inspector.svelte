<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import { ResourceLink } from "@milo-platform/view/resources";
    import { resourceURI } from "@milo-platform/plugin-ui/resource";
    import { language, t } from "$lib/i18n";
    import type { ContextReceipt } from "./context-receipt";

    let { receipt, disabled = false, open, graph }: {
        receipt: ContextReceipt; disabled?: boolean;
        open: (address: string) => void; graph: (address: string) => void;
    } = $props();
    let expanded = $state(false);
    const names = $derived(new Map(receipt.graph.nodes.map(({resource}) => [resourceURI(resource.ref), resource.title])));
</script>

<section class="context" aria-label={$t("agent.contextInspector")}>
    <Button size="sm" variant="outline" aria-expanded={expanded} onclick={() => expanded = !expanded}>
        {$t("agent.contextInspector")} · {receipt.graph.nodes.length} / {receipt.graph.edges.length}
    </Button>
    {#if expanded}
        <p class="hint">{$t("agent.contextSent")}</p>
        <dl>
            <dt>{$t("agent.contextResources")}</dt><dd>{receipt.graph.nodes.length}</dd>
            <dt>{$t("agent.contextRelations")}</dt><dd>{receipt.graph.edges.length}</dd>
            <dt>{$t("agent.contextBytes")}</dt><dd>{receipt.bytes}</dd>
            <dt>{$t("agent.contextTokens")}</dt><dd>≈ {receipt.estimatedTokens}</dd>
        </dl>
        {#if receipt.graph.truncated}<p class="hint" role="status">{$t("knowledge.graphTruncated")}</p>{/if}
        {#if receipt.graph.incomplete}<p class="hint" role="status">{$t("knowledge.graphIncomplete")}</p>{/if}
        {#if receipt.graph.incomingIndexed}<p class="hint">{$t("agent.contextIndexed")}</p>{/if}
        <h4>{$t("agent.contextSources")}</h4>
        <ul>
            {#each receipt.graph.nodes as node (resourceURI(node.resource.ref))}
                {@const address = resourceURI(node.resource.ref)}
                <li>
                    <ResourceLink label={node.resource.title} {address} {disabled} locale={$language} open={() => open(address)} />
                    <small>{address} · {$t("knowledge.revision")}: {node.resource.revision || "—"}</small>
                    <small>{node.depth === 0 ? $t("agent.contextSeed") : $t("agent.contextDistance") + " " + node.depth}</small>
                </li>
            {/each}
        </ul>
        {#if receipt.content}
            <h4>{$t("agent.contentExcerpts")}</h4>
            {#if receipt.content.truncated}<p class="hint">{$t("knowledge.graphTruncated")}</p>{/if}
            {#if receipt.content.incomplete}<p class="hint">{$t("knowledge.graphIncomplete")}</p>{/if}
            <ul>
                {#each receipt.content.excerpts as excerpt (resourceURI(excerpt.ref) + "#" + excerpt.fragmentId)}
                    {@const address = resourceURI(excerpt.ref)}
                    <li>
                        <ResourceLink label={names.get(address) || address} {address} {disabled} locale={$language} open={() => open(address)} />
                        <small>{address}#{excerpt.fragmentId} · {$t("knowledge.revision")}: {excerpt.revision}{excerpt.partial ? " · " + $t("agent.contentPartial") : ""}</small>
                        <p class="whitespace-pre-wrap wrap-anywhere">{excerpt.text}</p>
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
    .context { border: 1px solid var(--border); border-radius: .5rem; padding: .5rem; display: grid; gap: .4rem; overflow-wrap: anywhere; }
    dl { display: grid; grid-template-columns: 1fr auto; gap: .25rem .5rem; }
    dd { margin: 0; }
    h4 { font-weight: 600; }
    ul { display: grid; gap: .3rem; }
    li { display: grid; gap: .15rem; }
    small, .hint, dt { color: var(--muted-foreground); }
</style>
