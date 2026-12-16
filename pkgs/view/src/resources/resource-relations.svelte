<script lang="ts">
    import { untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import ResourceRelationList from "./resource-relation-list.svelte";
    import type { RelationOptions } from "./relation-types";
    let { address, revision, options, locale = "en", disabled = false }: {
        address: string; revision?: string; options: RelationOptions; locale?: "en" | "ru"; disabled?: boolean;
    } = $props();
    let navigation: AbortController | undefined;
    let opening = $state(false), failed = $state(false);
    $effect(() => {
        void address; void revision; void options.graph;
        untrack(() => { opening = false; failed = false; });
        return () => { navigation?.abort(); navigation = undefined; };
    });
    $effect(() => {
        if (disabled) untrack(() => { navigation?.abort(); navigation = undefined; opening = false; });
    });
    async function graph() {
        if (!options.graph || disabled || opening) return;
        const request = new AbortController();
        navigation = request;
        opening = true; failed = false;
        try { await options.graph(address, request.signal); }
        catch { if (!request.signal.aborted) failed = true; }
        finally { if (navigation === request) { navigation = undefined; opening = false; } }
    }
</script>
<div class="resource-relations">
    <ResourceRelationList {address} {revision} {options} {locale} disabled={disabled || opening} direction="incoming" />
    <ResourceRelationList {address} {revision} {options} {locale} disabled={disabled || opening} direction="outgoing" />
    {#if options.graph}
        <Button size="sm" variant="outline" disabled={disabled || opening} onclick={() => void graph()}>{locale === "ru" ? "Открыть граф" : "Open graph"}</Button>
        {#if failed}<p role="alert">{locale === "ru" ? "Не удалось открыть граф." : "Could not open graph."}</p>{/if}
    {/if}
</div>
<style>
    .resource-relations { display: grid; gap: .5rem; min-width: 0; }
</style>
