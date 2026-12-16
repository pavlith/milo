<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { validBlockID } from "@milo-platform/editor/blocks";
    import type { CollectionClient, Collection, SavedView } from "./collections";
    import type { Summary } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, choose, cancel }: {
        client: CollectionClient; locale: Locale;
        choose: (collectionId: string, viewId: string | null) => boolean; cancel: () => void;
    } = $props();
    let t = $derived(translator(locale));
    let search = $state("");
    let term = $state("");
    let page = $state("");
    let next = $state("");
    let results = $state.raw<Summary[]>([]);
    let selected = $state("");
    let collection = $state.raw<Collection>();
    let views = $state.raw<Summary[]>([]);
    let view = $state("");
    let busy = $state(true);
    let failed = $state(false);
    let insertFailed = $state(false);
    let retry = $state(0);
    $effect(() => {
        void retry;
        const request = new AbortController();
        const source = client, id = selected, query = term, after = page;
        busy = true; failed = false; collection = undefined; views = []; view = ""; insertFailed = false;
        if (!id) { results = []; next = ""; }
        void (async () => {
            try {
                if (id) {
                    const item = await source.get(id, request.signal);
                    if (!item || item.id !== id) throw Error("Collection unavailable");
                    const available = await source.views(item, request.signal);
                    if (!request.signal.aborted) { collection = item; views = available.filter(v => validBlockID(v.id)); }
                } else {
                    const result = await source.list(query, after, request.signal);
                    if (!request.signal.aborted) { results = result.items.filter(v => validBlockID(v.id)); next = result.next; }
                }
            } catch { if (!request.signal.aborted) failed = true; }
            finally { if (!request.signal.aborted) busy = false; }
        })();
        return () => request.abort();
    });
    let confirmation: AbortController | undefined;
    $effect(() => () => confirmation?.abort());
    async function insert() {
        if (!collection || busy || failed) return;
        const item = collection, target = view;
        const request = new AbortController();
        confirmation?.abort(); confirmation = request;
        busy = true; insertFailed = false;
        try {
            const current = await client.get(item.id, request.signal);
            if (!current || current.id !== item.id || current.revision !== item.revision) throw Error("Collection changed");
            if (target) {
                const saved: SavedView | null = await client.getView(current, target, request.signal);
                if (!saved || saved.id !== target || !saved.valid) throw Error("View unavailable");
            }
            request.signal.throwIfAborted();
            if (!choose(item.id, target || null)) insertFailed = true;
        } catch { if (!request.signal.aborted) failed = true; }
        finally { if (!request.signal.aborted) busy = false; }
    }
    function find() {
        if (busy || new TextEncoder().encode(search.trim()).length > 192) return;
        term = search.trim(); page = ""; retry++;
    }
</script>

<section class="picker" aria-label={t("embedChoose")} aria-busy={busy}>
    {#if !selected}
        <label>{t("collectionSearch")}<Input bind:value={search} maxlength={192} disabled={busy} /></label>
        <Button size="sm" disabled={busy} onclick={find}>{t("find")}</Button>
        {#each results as item (item.id)}
            <Button size="sm" variant="outline" disabled={busy} onclick={() => { selected = item.id; }}>{item.title}</Button>
        {/each}
        {#if !busy && !failed && !results.length}<p role="status">{t("collectionEmpty")}</p>{/if}
        {#if page}<Button size="sm" variant="ghost" disabled={busy} onclick={() => { page = ""; }}>{t("viewReset")}</Button>{/if}
        {#if next}<Button size="sm" variant="outline" disabled={busy} onclick={() => { page = next; }}>{t("nextPage")}</Button>{/if}
    {:else}
        <strong>{collection?.title ?? t("embedChooseView")}</strong>
        <label>{t("embedChooseView")}
            <select bind:value={view} disabled={busy || failed || !collection}>
                <option value="">{t("viewDefault")}</option>
                {#each views as item (item.id)}<option value={item.id}>{item.title}</option>{/each}
            </select>
        </label>
        <Button size="sm" disabled={busy || failed || !collection} onclick={insert}>{t("embedInsert")}</Button>
        <Button size="sm" variant="outline" disabled={busy} onclick={() => { selected = ""; }}>{t("embedChoose")}</Button>
    {/if}
    {#if busy}<p role="status">{t("loading")}</p>{/if}
    {#if failed}<p role="alert">{t("collectionFailed")}</p><Button size="sm" variant="outline" disabled={busy} onclick={() => retry++}>{t("retry")}</Button>{/if}
    {#if insertFailed}<p role="alert">{t("embedInsertFailed")}</p>{/if}
    <Button size="sm" variant="ghost" onclick={cancel}>{t("cancel")}</Button>
</section>
<style>
    .picker { display: grid; gap: var(--milo-space-2); padding: var(--milo-space-2); border-top: 1px solid var(--border); max-height: 22rem; overflow: auto; }
    label { display: grid; gap: var(--milo-space-1); }
    select { background: var(--background); color: var(--foreground); border: 1px solid var(--border); border-radius: var(--radius); padding: var(--milo-space-2); }
    [role="alert"] { color: var(--destructive); }
</style>
