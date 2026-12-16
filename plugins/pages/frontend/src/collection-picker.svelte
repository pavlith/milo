<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ResourcePicker, type ResourcePickerSelection } from "@milo-platform/view/resources";
    import { validBlockID } from "@milo-platform/editor/blocks";
    import type { CollectionClient, Collection, SavedView } from "./collections";
    import type { Summary } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, choose, cancel }: {
        client: CollectionClient; locale: Locale;
        choose: (collectionId: string, viewId: string | null) => boolean; cancel: () => void;
    } = $props();
    let t = $derived(translator(locale));
    let selected = $state("");
    let collection = $state.raw<Collection>();
    let views = $state.raw<Summary[]>([]);
    let view = $state("");
    let busy = $state(true);
    let failed = $state(false);
    let insertFailed = $state(false);
    let reload = $state(0);
    const provider = "collection";

    async function load(_provider: typeof provider, query: string, cursor: string, signal: AbortSignal) {
        const page = await client.list(query, cursor, signal);
        return { items: page.items.filter(item => validBlockID(item.id))
            .map(item => ({ id: item.id, label: item.title })), next: page.next };
    }

    function pick({ item }: ResourcePickerSelection<typeof provider>) {
        selected = item.id;
    }

    $effect(() => {
        void reload;
        const source = client, id = selected;
        if (!id) return;
        const request = new AbortController();
        busy = true; failed = false; collection = undefined; views = []; view = ""; insertFailed = false;
        void (async () => {
            try {
                const item = await source.get(id, request.signal);
                if (!item || item.id !== id) throw Error("Collection unavailable");
                const available = await source.views(item, request.signal);
                if (!request.signal.aborted) { collection = item; views = available.filter(v => validBlockID(v.id)); }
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
</script>

{#if !selected}
    <ResourcePicker local={[provider]} browse {load} {locale} onPick={pick} onCancel={cancel}
        labels={{ type: t("embedChoose"), search: t("collectionSearch"), find: t("find"), loading: t("loading"),
            failed: t("collectionFailed"), empty: t("collectionEmpty"), noProviders: t("collectionEmpty"),
            more: t("nextPage"), retry: t("retry"), cancel: t("cancel") }} />
{:else}
    <section class="picker" aria-label={t("embedChooseView")} aria-busy={busy}>
        <strong>{collection?.title ?? t("embedChooseView")}</strong>
        <label>{t("embedChooseView")}
            <select bind:value={view} disabled={busy || failed || !collection}>
                <option value="">{t("viewDefault")}</option>
                {#each views as item (item.id)}<option value={item.id}>{item.title}</option>{/each}
            </select>
        </label>
        <Button size="sm" disabled={busy || failed || !collection} onclick={insert}>{t("embedInsert")}</Button>
        <Button size="sm" variant="outline" disabled={busy} onclick={() => { selected = ""; }}>{t("embedChoose")}</Button>
        {#if busy}<LoadingState message={t("loading")} />{/if}
        {#if failed}
            <ErrorState message={t("collectionFailed")}>
                {#snippet retry()}<Button size="sm" variant="outline" disabled={busy} onclick={() => reload++}>{t("retry")}</Button>{/snippet}
            </ErrorState>
        {/if}
        {#if insertFailed}<ErrorState message={t("embedInsertFailed")} />{/if}
        <Button size="sm" variant="ghost" onclick={cancel}>{t("cancel")}</Button>
    </section>
{/if}
<style>
    .picker { display: grid; gap: var(--milo-space-2); padding: var(--milo-space-2); border-top: 1px solid var(--border); max-height: 22rem; overflow: auto; }
    label { display: grid; gap: var(--milo-space-1); }
    select { background: var(--background); color: var(--foreground); border: 1px solid var(--border); border-radius: var(--radius); padding: var(--milo-space-2); }
</style>
