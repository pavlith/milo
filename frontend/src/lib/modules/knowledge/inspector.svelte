<script lang="ts">
    import { onDestroy } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { t } from "$lib/i18n";
    import { KnowledgeInspect } from "../../../../bindings/github.com/pavlith/milo/desktop/host";

    type ResourceRef = { owner: string; type: string; id: string };
    type Resource = { ref: ResourceRef; title: string; revision: string };
    type Inspection = {
        resource: Resource;
        relationsSupported: boolean;
        relationsLoaded: boolean;
        outgoing: { kind: string; resource: Resource }[];
    };
    let address = $state("");
    let result = $state.raw<Inspection>();
    let busy = $state(false);
    let failed = $state(false);
    let controller: AbortController | undefined;

    function uri(ref: ResourceRef) {
        return `milo://${ref.owner}/${ref.type}/${ref.id}`;
    }

    async function inspect(includeRelations: boolean) {
        const selected = address.trim();
        if (!selected || busy) return;
        const request = new AbortController();
        controller = request;
        result = undefined;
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

    function cancel() {
        controller?.abort();
        controller = undefined;
        busy = false;
        result = undefined;
    }

    onDestroy(cancel);
</script>

<div class="knowledge-inspector">
    <p class="hint">{$t("knowledge.description")}</p>
    <label for="knowledge-address">{$t("knowledge.address")}</label>
    <input id="knowledge-address" bind:value={address} disabled={busy} placeholder="milo://owner/type/id" maxlength="419" />
    <div class="buttons">
        <Button size="sm" variant="outline" disabled={busy || !address.trim()} onclick={() => void inspect(false)}>{$t("knowledge.inspect")}</Button>
        <Button size="sm" disabled={busy || !address.trim()} onclick={() => void inspect(true)}>{$t("knowledge.refreshLinks")}</Button>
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
                    <button class="edge" type="button" onclick={() => { address = uri(edge.resource.ref); void inspect(false); }}>
                        <span class="hint">{edge.kind}</span>
                        <span>{edge.resource.title}</span>
                        <span class="hint address">{uri(edge.resource.ref)}</span>
                    </button>
                {/each}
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
