<script lang="ts" generics="K extends string">
    import { untrack } from "svelte";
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
    import { uniqueProviderKeys, uniqueResourceItems, selectionKey, toggleResourceSelection } from "./selection";

    let { discover, local = [], defaultProvider, labelFor, locale = "en", load, labels, disabled = false, onPick, onCancel,
        multiple }: {
        discover: (signal: AbortSignal) => Promise<readonly ResourcePickerProvider<K>[]>;
        local?: readonly K[];
        defaultProvider?: K;
        labelFor?: (key: K) => string;
        locale?: string;
        load: (provider: K, search: string, signal: AbortSignal) => Promise<readonly ResourcePickerItem[]>;
        labels: ResourcePickerLabels;
        disabled?: boolean;
        onPick?: (value: ResourcePickerSelection<K>) => void;
        onCancel?: () => void;
        multiple?: {
            selected: readonly ResourcePickerSelection<K>[];
            limit: number;
            change: (selected: ResourcePickerSelection<K>[]) => void;
        };
    } = $props();

    let providers = $state.raw<readonly ResourcePickerProvider<K>[]>([]);
    let provider = $state<K | undefined>(undefined);
    let query = $state("");
    let items = $state.raw<ResourcePickerItem[]>([]);
    let discovery = $state<"loading" | "ready" | "failed">("loading");
    let phase = $state<"idle" | "loading" | "ready" | "failed">("idle");
    let revision = $state(0);
    let lookup: AbortController | undefined;
    const options = $derived(uniqueProviderKeys([...local, ...providers.map(item => item.value)]).map(value => {
        const metadata = providers.find(item => item.value === value);
        const title = metadata?.title;
        return { value, label: title ? (locale === "ru" ? title.ru : title.en) : labelFor?.(value) ?? value };
    }));
    const ProviderIcon = $derived(resourceIcon(providers.find(item => item.value === provider)?.icon));
    const selectedKeys = $derived(new Set(multiple?.selected.map(selectionKey) ?? []));
    const validSearch = $derived(!!query.trim() && new TextEncoder().encode(query.trim()).length <= 192);

    function resetSearch() {
        lookup?.abort();
        lookup = undefined;
        items = [];
        phase = "idle";
    }

    $effect(() => {
        revision;
        const fetch = discover;
        const request = new AbortController();
        untrack(() => {
            resetSearch();
            providers = [];
            provider = defaultProvider && local.includes(defaultProvider) ? defaultProvider : local[0];
            discovery = "loading";
        });
        void (async () => {
            try {
                const found = await fetch(request.signal);
                if (request.signal.aborted) return;
                providers = found;
                const keys = uniqueProviderKeys([...local, ...providers.map(item => item.value)]);
                if (!provider || !keys.includes(provider)) {
                    provider = defaultProvider && keys.includes(defaultProvider) ? defaultProvider : keys[0];
                }
                discovery = "ready";
            } catch {
                if (!request.signal.aborted) discovery = "failed";
            }
        })();
        return () => { request.abort(); lookup?.abort(); };
    });

    async function find() {
        const chosen = provider;
        const term = query.trim();
        if (!chosen || disabled || discovery === "loading" || !validSearch) return;
        resetSearch();
        const request = new AbortController();
        lookup = request;
        phase = "loading";
        try {
            const found = await load(chosen, term, request.signal);
            if (request.signal.aborted || lookup !== request) return;
            items = uniqueResourceItems(found);
            phase = "ready";
        } catch {
            if (!request.signal.aborted && lookup === request) phase = "failed";
        }
    }

    function choose(item: ResourcePickerItem) {
        if (!provider || disabled || phase !== "ready") return;
        const value = { provider, item };
        if (multiple) multiple.change(toggleResourceSelection(multiple.selected, value, multiple.limit));
        else onPick?.(value);
    }
</script>

<section class="resource-picker" aria-label={labels.type} aria-busy={discovery === "loading" || phase === "loading"}>
    {#if options.length && provider}
        <ValueSelector label={labels.type} value={provider} {options} disabled={disabled || discovery === "loading"}
            change={value => { provider = value; resetSearch(); }} />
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
                {disabled} oninput={event => { query = event.currentTarget.value; resetSearch(); }} />
            <Button type="submit" variant="outline" size="sm" disabled={disabled || !validSearch || phase === "loading"}>{labels.find}</Button>
        </form>
        {#if phase === "loading"}
            <LoadingState message={labels.loading} />
        {:else if phase === "failed"}
            <ErrorState message={labels.failed}>
                {#snippet retry()}<Button variant="outline" size="sm" {disabled} onclick={find}>{labels.retry}</Button>{/snippet}
            </ErrorState>
        {:else if phase === "ready" && !items.length}
            <NoResultsState message={labels.empty} />
        {:else if items.length}
            <ListView {items} keyOf={item => item.id} aria-label={labels.search}>
                {#snippet row(item)}
                    {@const checked = provider ? selectedKeys.has(selectionKey({ provider, item })) : false}
                    <ListItem interactive selected={checked}>
                        <Button variant="ghost" class="resource-result" aria-pressed={multiple ? checked : undefined}
                            disabled={disabled || !!(multiple && !checked && multiple.selected.length >= multiple.limit)}
                            onclick={() => choose(item)}>
                            {#if checked}<CheckIcon aria-hidden="true" />{:else}<ProviderIcon aria-hidden="true" />{/if}
                            <span class="result-text">{item.label}{#if item.detail}<small>{item.detail}</small>{/if}</span>
                        </Button>
                    </ListItem>
                {/snippet}
            </ListView>
        {/if}
    {/if}
    {#if multiple?.selected.length}
        <ul class="selected" aria-label={labels.selected ?? labels.type}>
            {#each multiple.selected as value (selectionKey(value))}
                <li><Button variant="outline" size="sm" {disabled} aria-label={(labels.remove ?? labels.cancel) + " · " + value.item.label}
                    onclick={() => { if (multiple) multiple.change(multiple.selected.filter(item => selectionKey(item) !== selectionKey(value))); }}>
                    {value.item.label} · ×
                </Button></li>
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
