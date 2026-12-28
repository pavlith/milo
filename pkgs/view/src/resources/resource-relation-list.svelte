<script lang="ts">
    import { untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { resourceIcon } from "./icons";
    import { mergeRelationPage, canLoadMore, type RelationListState } from "./relation-pages";
    import type { RelationDirection, RelationOptions, RelationRequest } from "./relation-types";

    let { address, revision, direction, options, locale = "en", disabled = false }: {
        address: string; revision?: string; direction: RelationDirection;
        options: RelationOptions; locale?: "en" | "ru"; disabled?: boolean;
    } = $props();
    let kind = $state("");
    let page = $state.raw<RelationListState>();
    let loading = $state(false), failed = $state(false), opening = $state(false), openFailed = $state(false);
    let read: AbortController | undefined;
    let navigation: AbortController | undefined;
    const text = $derived(locale === "ru" ? {
        incoming: "Входящие связи", outgoing: "Исходящие связи",
        indexed: "Только проверенные связи из индекса; список может быть неполным.",
        load: "Загрузить", more: "Ещё", refresh: "Обновить", retry: "Загрузить заново", cancel: "Отмена",
        loading: "Загрузка…", failed: "Не удалось загрузить связи или снимок изменился.",
        partial: "Некоторые связи недоступны.", empty: "Связи не найдены.", unsupported: "Провайдер не поддерживает исходящие связи.",
        limit: "Достигнут лимит просмотра.", open: "Открыть ресурс", openFailed: "Не удалось открыть ресурс."
    } : {
        incoming: "Incoming relations", outgoing: "Outgoing relations",
        indexed: "Verified indexed links only; this list may be incomplete.",
        load: "Load", more: "Load more", refresh: "Refresh", retry: "Reload", cancel: "Cancel",
        loading: "Loading…", failed: "Could not load relations or the snapshot changed.",
        partial: "Some relations are unavailable.", empty: "No relations found.", unsupported: "The provider does not support outgoing relations.",
        limit: "Viewing limit reached.", open: "Open resource", openFailed: "Could not open resource."
    });

    function stop() {
        read?.abort(); read = undefined;
        navigation?.abort(); navigation = undefined;
        loading = false; opening = false;
    }
    // Changing identities, revision, direction or loader invalidates all
    // pending reads and accumulated rows. Unmount also cancels navigation.
    $effect(() => {
        void kind; void address; void revision; void direction; void options.load;
        untrack(() => { page = undefined; failed = false; openFailed = false; stop(); });
        return () => { read?.abort(); navigation?.abort(); };
    });
    $effect(() => {
        if (disabled) untrack(stop);
    });
    async function load(more = false) {
        if (disabled || loading || opening || (more && !canLoadMore(page))) return;
        const previous = more ? page : undefined;
        const request: RelationRequest = { address, direction, after: previous?.next ?? 0,
            ...(kind ? { kind } : {}),
            ...(previous?.snapshot ? { snapshot: previous.snapshot } : {}) };
        const controller = new AbortController();
        read = controller;
        loading = true; failed = false; openFailed = false;
        if (!more) page = undefined;
        try {
            const result = await options.load(request, controller.signal);
            if (!controller.signal.aborted && read === controller) page = mergeRelationPage(previous, request, result);
        } catch {
            if (!controller.signal.aborted && read === controller) { page = undefined; failed = true; }
        } finally {
            if (read === controller) { read = undefined; loading = false; }
        }
    }
    async function open(target: string) {
        if (!options.open || disabled || opening || loading) return;
        const controller = new AbortController();
        navigation = controller;
        opening = true; openFailed = false;
        try { await options.open(target, controller.signal); }
        catch { if (!controller.signal.aborted) openFailed = true; }
        finally { if (navigation === controller) { navigation = undefined; opening = false; } }
    }
</script>

<section class="relation-list" aria-label={text[direction]} aria-busy={loading}>
    <input class="kind" bind:value={kind} maxlength="64" pattern="[a-z][a-z0-9-]*" placeholder={locale === "ru" ? "Тип связи" : "Relation kind"} aria-label={locale === "ru" ? "Тип связи" : "Relation kind"} {disabled} />
    <header>
        <h4>{text[direction]}{#if page} ({page.items.length}){/if}</h4>
        <Button size="xs" variant="outline" disabled={disabled || loading || opening || (!!kind && !/^[a-z][a-z0-9-]*$/.test(kind))} onclick={() => void load()}>
            {failed ? text.retry : page ? text.refresh : text.load}
        </Button>
        {#if loading}<Button size="xs" variant="ghost" onclick={stop}>{text.cancel}</Button>{/if}
    </header>
    {#if direction === "incoming"}<p class="hint">{text.indexed}</p>{/if}
    {#if loading}<p role="status" class="hint">{text.loading}</p>{/if}
    {#if failed}<p role="alert" class="hint">{text.failed}</p>{/if}
    {#if page}
        {#if !page.supported}<p class="hint">{text.unsupported}</p>{/if}
        {#if page.incomplete}<p role="status" class="hint">{text.partial}</p>{/if}
        {#if page.supported && !page.items.length && !page.next && !page.incomplete}<p class="hint">{text.empty}</p>{/if}
        <ul>
            {#each page.items as item (item.key)}
                {@const Icon = resourceIcon(options.icon?.(item))}
                <li>
                    {#snippet row()}
                        <Icon aria-hidden="true" />
                        <span class="row-text"><strong>{item.title}</strong>
                            <small title={item.kind}>{options.label?.(item, direction, locale) ?? item.kind}</small>
                            <small class="address">{item.address}</small>
                        </span>
                    {/snippet}
                    {#if options.open}
                        <button class="row" type="button" disabled={disabled || loading || opening} title={text.open + " · " + item.address} onclick={() => void open(item.address)}>
                            {@render row()}
                        </button>
                    {:else}<div class="row">{@render row()}</div>{/if}
                </li>
            {/each}
        </ul>
        {#if canLoadMore(page)}
            <Button size="xs" variant="outline" disabled={disabled || loading || opening} onclick={() => void load(true)}>{text.more}</Button>
        {:else if page.next}<p role="status" class="hint">{text.limit}</p>{/if}
    {/if}
    {#if openFailed}<p role="alert" class="hint">{text.openFailed}</p>{/if}
</section>

<style>
    .kind { width: 100%; background: transparent; color: inherit; border: 1px solid var(--border); padding: .25rem .5rem; }
    .relation-list { display: grid; gap: .35rem; min-width: 0; border-top: 1px solid var(--border); padding-top: .5rem; }
    header { display: flex; flex-wrap: wrap; align-items: center; gap: .25rem; }
    h4 { flex: 1; font-weight: 600; }
    ul { display: grid; gap: .25rem; list-style: none; padding: 0; margin: 0; }
    .row { display: flex; align-items: flex-start; gap: .4rem; width: 100%; min-width: 0; text-align: start; border: 1px solid var(--border); border-radius: var(--radius); padding: .35rem; }
    button.row:hover:not(:disabled) { background: var(--accent); }
    button.row:focus-visible { outline: 2px solid var(--ring); }
    .row :global(svg) { flex-shrink: 0; width: 1rem; height: 1rem; margin-top: .15rem; }
    .row-text { min-width: 0; display: grid; overflow-wrap: anywhere; }
    small, .hint { color: var(--muted-foreground); font-size: var(--milo-text-caption); }
    .address { overflow-wrap: anywhere; }
</style>
