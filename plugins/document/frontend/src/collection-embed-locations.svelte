<script lang="ts">
    import { onMount } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import type { CollectionClient, EmbedLocation } from "./collections";
    import type { DocumentClient } from "./client";
    import { translator, type Locale } from "./i18n";
    let { client, documents, locale, collectionId, disabled, onDataChanged }: {
        client: CollectionClient; documents: DocumentClient; locale: Locale; collectionId: string; disabled: boolean;
        onDataChanged: (listener: () => void) => () => void;
    } = $props();
    let t = $derived(translator(locale));
    let items = $state.raw<EmbedLocation[]>([]);
    let next = $state("");
    let busy = $state(false);
    let failed = $state(false);
    let openFailed = $state(false);
    let scope: AbortController | undefined;
    let navigation: AbortController | undefined;
    async function load(more = false) {
        scope?.abort();
        const request = new AbortController();
        scope = request; busy = true; failed = false;
        if (!more) { items = []; next = ""; }
        try {
            const page = await client.embeds(collectionId,more ? next : "",request.signal);
            if (request.signal.aborted) return;
            const unique = new Map((more ? items : []).map(item => [item.blockId,item]));
            for (const item of page.items) unique.set(item.blockId,item);
            items = [...unique.values()]; next = page.next;
        } catch { if (!request.signal.aborted) failed = true; }
        finally { if (scope === request) busy = false; }
    }
    async function openLocation(blockId: string) {
        if (disabled) return;
        navigation?.abort();
        const request = new AbortController(); navigation = request; openFailed = false;
        try {
            const item = await client.embedLocation(collectionId,blockId,request.signal);
            if (!item || item.blockId !== blockId) throw Error("Location unavailable");
            request.signal.throwIfAborted();
            await documents.openBlock(item.documentId,item.blockId);
        } catch { if (!request.signal.aborted) { openFailed = true; void load(); } }
    }
    onMount(() => {
        const release = onDataChanged(() => { void load(); });
        void load();
        return () => { release(); scope?.abort(); navigation?.abort(); };
    });
</script>
<section aria-label={t("embedLocations")} aria-busy={busy}>
    <p>{t("embedLocationsHint")}</p>
    <Button size="sm" variant="outline" disabled={busy} onclick={() => load()}>{t("reload")}</Button>
    {#if busy}<p role="status">{t("loading")}</p>{/if}
    {#if failed}<p role="alert">{t("collectionFailed")}</p>
    {:else if !busy && !items.length}<p>{t("embedLocationsEmpty")}</p>{/if}
    {#if openFailed}<p role="alert">{t("blockMissing")}</p>{/if}
    {#each items as item (item.blockId)}
        <div class="location">
            <Button size="sm" variant="ghost" {disabled} onclick={() => openLocation(item.blockId)}>{item.documentTitle}</Button>
            <span>{t("embedLocationBlock")} {item.position+1} · {item.viewId ? item.viewTitle || t("embedViewMissing") : t("viewDefault")}</span>
        </div>
    {/each}
    {#if next}<Button size="sm" disabled={busy} onclick={() => load(true)}>{t("more")}</Button>{/if}
</section>
<style>
    section { display: grid; gap: var(--milo-space-2); }
    .location { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-2); min-width: 0; overflow-wrap: anywhere; }
    .location span { color: var(--muted-foreground); }
</style>
