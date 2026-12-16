<script lang="ts" generics="K extends string">
    import { untrack, type Snippet } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { NoResultsState } from "@milo-platform/ui/empty-state";
    import CheckIcon from "@lucide/svelte/icons/check";
    import ValueSelector from "../filters/value-selector.svelte";
    import ListView from "../collections/list/list-view.svelte";
    import ListItem from "../collections/list/list-item.svelte";
    import { resourceIcon } from "./icons";
    import type { ResourcePickerProvider, ResourcePickerItem, ResourcePickerLabels, ResourcePickerSelection } from "./types";
    import { uniqueProviderKeys, selectionKey, toggleResourceSelection } from "./selection";
    import { paged } from "../state/paged.svelte";
    import type { Page } from "../state/pagination";

    let { discover, local = [], defaultProvider, labelFor, locale = "en", load, labels, disabled = false, onPick, onCancel,
        browse = false, selection, selectedAction }: {
        discover?: (signal: AbortSignal) => Promise<readonly ResourcePickerProvider<K>[]>;
        local?: readonly K[];
        defaultProvider?: K;
        labelFor?: (key: K) => string;
        locale?: string;
        load: (provider: K, search: string, cursor: string, signal: AbortSignal) => Promise<Page<ResourcePickerItem, string>>;
        labels: ResourcePickerLabels;
        disabled?: boolean;
        onPick?: (value: ResourcePickerSelection<K>) => void;
        onCancel?: () => void;
        browse?: boolean;
        selectedAction?: Snippet<[ResourcePickerSelection<K>]>;
        selection?: {
            selected: readonly ResourcePickerSelection<K>[];
            limit: number;
            replace?: boolean;
            change: (selected: ResourcePickerSelection<K>[]) => void;
        };
    } = $props();

    let providers = $state.raw<readonly ResourcePickerProvider<K>[]>([]);
    let provider = $state<K | undefined>(undefined);
    let query = $state("");
    let discovery = $state<"loading" | "ready" | "failed">("loading");
    let revision = $state(0);
    const options = $derived(uniqueProviderKeys([...local, ...providers.map(item => item.value)]).map(value => {
        const metadata = providers.find(item => item.value === value);
        const title = metadata?.title;
        return { value, label: title ? (locale === "ru" ? title.ru : title.en) : labelFor?.(value) ?? value };
    }));
    const ProviderIcon = $derived(resourceIcon(providers.find(item => item.value === provider)?.icon));
    const selectedKeys = $derived(new Set(selection?.selected.map(selectionKey) ?? []));
    const validSearch = $derived((browse || !!query.trim()) && new TextEncoder().encode(query.trim()).length <= 192);

    const results = paged(async (cursor: string, signal) => {
        if (!provider) throw Error("Missing resource provider");
        const page = await load(provider, query.trim(), cursor, signal);
        return { items: page.items.filter(item => item.id), next: page.next };
    }, "", item => item.id);

    $effect(() => {
        revision;
        const fetch = discover, localKeys = local, preferred = defaultProvider;
        const request = new AbortController();
        untrack(() => {
            results.invalidate(true);
            providers = [];
            provider = preferred && localKeys.includes(preferred) ? preferred : localKeys[0];
            discovery = "loading";
        });
        void (async () => {
            try {
                const found = await fetch?.(request.signal) ?? [];
                if (request.signal.aborted) return;
                providers = found;
                const keys = uniqueProviderKeys([...localKeys, ...found.map(item => item.value)]);
                if (!provider || !keys.includes(provider)) {
                    provider = preferred && keys.includes(preferred) ? preferred : keys[0];
                }
                discovery = "ready";
            } catch {
                if (!request.signal.aborted) discovery = "failed";
            }
        })();
        return () => { request.abort(); results.invalidate(); };
    });

    $effect(() => {
        if (browse && provider && discovery === "ready") untrack(find);
    });

    function find() {
        if (!provider || disabled || discovery === "loading" || !validSearch) return;
        results.invalidate(true);
        void results.refresh();
    }

    function choose(item: ResourcePickerItem) {
        if (!provider || disabled || !results.loaded || results.loading) return;
        const value = { provider, item };
        if (selection) {
            const previous = selection.replace && !selectedKeys.has(selectionKey(value)) ? [] : selection.selected;
            selection.change(toggleResourceSelection(previous, value, selection.limit));
        } else onPick?.(value);
    }
</script>

<section class="resource-picker" aria-label={labels.type} aria-busy={discovery === "loading" || results.loading}>
    {#if options.length > 1 && provider}
        <ValueSelector label={labels.type} value={provider} {options} disabled={disabled || discovery === "loading"}
            change={value => { provider = value; results.invalidate(true); }} />
    {/if}
    {#if discovery === "loading"}
        <LoadingState message={labels.loading} />
    {:else if discovery === "failed"}
        <ErrorState message={labels.failed}>
            {#snippet retry()}<Button variant="outline" size="sm" {disabled} onclick={() => revision++}>{labels.retry}</Button>{/snippet}
        </ErrorState>
    {:else if !options.length}
        <NoResultsState message={labels.noProviders} />
    {/if}
    {#if provider && discovery !== "loading"}
        <form class="search" onsubmit={event => { event.preventDefault(); void find(); }}>
            <Input type="text" value={query} maxlength={192} aria-label={labels.search} placeholder={labels.search}
                {disabled} oninput={event => { query = event.currentTarget.value; results.invalidate(true); }} />
            <Button type="submit" variant="outline" size="sm" disabled={disabled || !validSearch || results.loading}>{labels.find}</Button>
        </form>
        {#if results.loading && !results.loaded}
            <LoadingState message={labels.loading} />
        {:else if results.failed}
            <ErrorState message={labels.failed}>
                {#snippet retry()}<Button variant="outline" size="sm" {disabled} onclick={() => void results.retry()}>{labels.retry}</Button>{/snippet}
            </ErrorState>
        {:else if results.loaded && !results.items.length}
            <NoResultsState message={labels.empty} />
        {:else if results.items.length}
            <ListView items={results.items} keyOf={item => item.id} aria-label={labels.search}>
                {#snippet row(item)}
                    {@const checked = provider ? selectedKeys.has(selectionKey({ provider, item })) : false}
                    <ListItem interactive selected={checked}>
                        <Button variant="ghost" class="resource-result" aria-pressed={selection ? checked : undefined}
                            disabled={disabled || results.loading || !!(selection && !selection.replace && !checked && selection.selected.length >= selection.limit)}
                            onclick={() => choose(item)}>
                            {#if checked}<CheckIcon aria-hidden="true" />{:else}<ProviderIcon aria-hidden="true" />{/if}
                            <span class="result-text">{item.label}{#if item.detail}<small>{item.detail}</small>{/if}</span>
                        </Button>
                    </ListItem>
                {/snippet}
            </ListView>
        {/if}
    {/if}
    {#if results.next && labels.more && !results.failed}
        <Button size="sm" variant="outline" disabled={disabled || results.loading} onclick={() => void results.more()}>{labels.more}</Button>
    {/if}
    {#if selection?.selected.length}
        <ul class="selected" aria-label={labels.selected ?? labels.type}>
            {#each selection.selected as value (selectionKey(value))}
                <li><Button variant="outline" size="sm" {disabled} aria-label={(labels.remove ?? labels.cancel) + " · " + value.item.label}
                    onclick={() => { if (selection) selection.change(selection.selected.filter(item => selectionKey(item) !== selectionKey(value))); }}>
                    {value.item.label} · ×
                </Button>{#if selectedAction}{@render selectedAction(value)}{/if}</li>
            {/each}
        </ul>
    {/if}
    {#if onCancel}<div class="actions"><Button variant="ghost" size="sm" {disabled} onclick={onCancel}>{labels.cancel}</Button></div>{/if}
</section>

<style>
    .resource-picker { display: grid; gap: var(--milo-space-2); min-inline-size: 0; border: 1px solid var(--border); padding: var(--milo-space-2); border-radius: var(--radius); }
    .search { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-2); }
    .search > :global(input) { flex: 1 1 12rem; min-inline-size: 0; }
    .resource-picker :global(.resource-result) { width: 100%; justify-content: start; text-align: start; height: auto; min-block-size: var(--milo-control); white-space: normal; }
    .result-text { display: grid; min-inline-size: 0; overflow-wrap: anywhere; }
    small { color: var(--muted-foreground); }
    .selected, .actions { display: flex; flex-wrap: wrap; gap: var(--milo-space-2); margin: 0; padding: 0; list-style: none; }
</style>
