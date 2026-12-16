<script lang="ts">
    import { onMount } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import type { CollectionClient, RecordBacklink } from "./collections";
    import { translator, type Locale } from "./i18n";
    let { client, locale, id, disabled, onOpen }: {
        client: CollectionClient; locale: Locale; id: string; disabled: boolean; onOpen: (id: string) => void;
    } = $props();
    let t = $derived(translator(locale));
    let items = $state.raw<RecordBacklink[]>([]);
    let next = $state("");
    let busy = $state(false);
    let failed = $state(false);
    let scope: AbortController | undefined;
    async function load(more = false) {
        scope?.abort();
        const request = new AbortController();
        scope = request; busy = true; failed = false;
        if (!more) { items = []; next = ""; }
        try {
            const page = await client.backlinks(id,more ? next : "",request.signal);
            if (request.signal.aborted) return;
            const unique = new Map((more ? items : []).map(item => [item.relationId+":"+item.recordId,item]));
            for (const item of page.items) unique.set(item.relationId+":"+item.recordId,item);
            items = [...unique.values()]; next = page.next;
        } catch { if (!request.signal.aborted) failed = true; }
        finally { if (scope === request) busy = false; }
    }
    onMount(() => { void load(); return () => scope?.abort(); });
</script>
<section aria-label={t("relationBacklinks")}>
    <h3>{t("relationBacklinks")}</h3>
    <p>{t("relationLive")}</p>
    <Button size="sm" variant="outline" disabled={disabled || busy} onclick={() => load()}>{t("reload")}</Button>
    {#if busy}<p role="status">{t("loading")}</p>{/if}
    {#if failed}<p role="alert">{t("collectionFailed")}</p>{:else if !busy && !items.length}<p>{t("relationNone")}</p>{/if}
    {#each items as item (item.relationId+":"+item.recordId)}
        <div class="link">
            <span>{item.collectionTitle} · {item.relationName}</span>
            <Button size="sm" variant="ghost" {disabled} onclick={() => onOpen(item.recordId)}>{item.recordTitle}</Button>
        </div>
    {/each}
    {#if next}<Button size="sm" disabled={disabled || busy} onclick={() => load(true)}>{t("more")}</Button>{/if}
</section>
<style>
    section { display: grid; gap: var(--milo-space-2); }
    .link { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-2); }
</style>
