<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import type { CollectionClient } from "./collections";
    import type { Summary } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, target, exclude = "", single, selected, disabled, onChange, onOpen }: {
        client: CollectionClient; locale: Locale; target?: string; exclude?: string;
        single: boolean; selected: readonly string[]; disabled: boolean;
        onChange: (ids: string[]) => void; onOpen?: (id: string) => void;
    } = $props();
    let t = $derived(translator(locale));
    let search = $state("");
    let applied = "";
    let items = $state.raw<Summary[]>([]);
    let titles = $state.raw<Record<string,string>>({});
    let next = $state("");
    let busy = $state(false);
    let failed = $state(false);
    let scope: AbortController | undefined;
    let metadataScope: AbortController | undefined;
    let revision = 0;
    async function load(more = false) {
        scope?.abort();
        const request = new AbortController();
        scope = request;
        if (!more) { applied = search.trim(); items = []; next = ""; }
        busy = true; failed = false;
        try {
            let page;
            if (target) {
                const collection = await client.get(target,request.signal);
                if (!collection) throw Error("Missing target collection");
                if (more && revision !== collection.revision) {
                    items = []; next = ""; more = false;
                }
                revision = collection.revision;
                page = await client.records(collection,applied,more ? next : "",request.signal);
            } else page = await client.list(applied,more ? next : "",request.signal);
            if (request.signal.aborted) return;
            const unique = new Map((more ? items : []).map(item => [item.id,item]));
            const labels = {...titles};
            for (const item of page.items) {
                if (item.id !== exclude) unique.set(item.id,item);
                labels[item.id] = item.title;
            }
            items = [...unique.values()]; titles = labels; next = page.next;
        } catch { if (!request.signal.aborted) failed = true; }
        finally { if (scope === request) busy = false; }
    }
    function choose(item: Summary) {
        if (disabled) return;
        titles = {...titles,[item.id]:item.title};
        if (selected.includes(item.id)) onChange(selected.filter(id => id !== item.id));
        else if (single) onChange([item.id]);
        else if (selected.length < 32) onChange([...selected,item.id]);
    }
    onMount(() => {
        void load();
        const request = new AbortController();
        metadataScope = request;
        const initial = untrack(() => [...selected]);
        void (async () => {
            for (const id of initial) {
                try {
                    const item = target ? await client.record(id,request.signal) : await client.get(id,request.signal);
                    if (request.signal.aborted) return;
                    if (item) titles = {...titles,[id]:item.title};
                } catch { if (request.signal.aborted) return; }
            }
        })();
        return () => { scope?.abort(); metadataScope?.abort(); };
    });
</script>
<section class="picker" aria-label={target ? t("relationPick") : t("relationTarget")} aria-busy={busy}>
    <strong>{t("relationSelected")}</strong>
    {#if !selected.length}<p>{t("relationNone")}</p>{/if}
    {#each selected as id (id)}
        <div class="line">
            <span>{titles[id] ?? id}</span>
            {#if onOpen}<Button size="sm" variant="ghost" {disabled} onclick={() => onOpen?.(id)}>{t("relationOpen")}</Button>{/if}
            <Button size="sm" variant="ghost" {disabled} onclick={() => onChange(selected.filter(value => value !== id))}>{t("remove")}</Button>
        </div>
    {/each}
    <div class="line">
        <Input aria-label={target ? t("relationRecordSearch") : t("collectionSearch")} bind:value={search} maxlength={192} {disabled} />
        <Button size="sm" disabled={disabled || busy} onclick={() => load()}>{t("find")}</Button>
    </div>
    {#if busy}<p role="status">{t("loading")}</p>{/if}
    {#if failed}<p role="alert">{t("collectionFailed")}</p>{/if}
    {#each items as item (item.id)}
        <div class="line">
            <span>{item.title}</span>
            <Button size="sm" variant="outline" disabled={disabled || (!single && selected.length >= 32 && !selected.includes(item.id))} onclick={() => choose(item)}>{selected.includes(item.id) ? t("remove") : t("relationChoose")}</Button>
        </div>
    {/each}
    {#if next}<Button size="sm" variant="outline" disabled={disabled || busy} onclick={() => load(true)}>{t("more")}</Button>{/if}
</section>
<style>
    .picker { display: grid; gap: var(--milo-space-2); min-width: 0; }
    .line { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-2); }
    .line > span { flex: 1; min-width: 0; overflow-wrap: anywhere; }
</style>
