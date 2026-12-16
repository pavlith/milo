<script lang="ts" generics="T">
    import { tick, untrack, type Snippet } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState, Skeleton } from "@milo-platform/ui/loading-state";

    let { resource, load, onDataChanged, onRefresh, loading, empty, failed, retry, children, standalone = true }: {
        resource?: string;
        load: (resource: string, signal: AbortSignal) => Promise<T | null | undefined>;
        onDataChanged?: (refresh: () => void) => () => void;
        onRefresh?: (refresh: () => void | Promise<void>) => () => void;
        loading: string;
        empty: string;
        failed: string;
        retry: string;
        children: Snippet<[T]>;
        standalone?: boolean;
    } = $props();
    let value = $state.raw<T | null>();
    let error = $state(false);
    let busy = $state(false);
    let viewport = $state<HTMLDivElement | null>(null);
    let previousResource: string | undefined;
    let version = $state(0);
    let pending: Promise<void> | undefined;
    function reload() { version++; }
    $effect(() => onDataChanged?.(reload));
    $effect(() => {
        if (!resource) return;
        return onRefresh?.(async () => {
            reload();
            await tick();
            await pending;
        });
    });
    $effect(() => {
        version;
        const id = resource;
        error = false;
        const changed = id !== previousResource;
        previousResource = id;
        if (changed) {
            value = id ? undefined : null;
            untrack(() => { if (viewport) viewport.scrollTop = 0; });
        }
        busy = !!id;
        if (!id) { pending = undefined; value = null; return; }
        const request = new AbortController();
        const read = untrack(() => load);
        pending = read(id, request.signal).then(result => {
            if (!request.signal.aborted) value = result ?? null;
        }).catch(() => {
            if (!request.signal.aborted) error = true;
        }).finally(() => {
            if (!request.signal.aborted) busy = false;
        });
        return () => request.abort();
    });
</script>

<div class="details" class:standalone data-slot="entity-details" aria-busy={busy} bind:this={viewport}>
    {#if error}
        <ErrorState message={failed}>
            {#snippet retry()}<Button variant="outline" size="sm" onclick={() => { version++; }}>{retry}</Button>{/snippet}
        </ErrorState>
    {/if}
    {#if value != null}
        {@render children(value)}
    {:else if !error}
        {#if busy && resource}
            <LoadingState message={loading} />
            <Skeleton rows={2} />
        {:else}
            <EmptyState message={empty} />
        {/if}
    {/if}
</div>

<style>
    .details {
        display: grid;
        grid-template-columns: minmax(0, 1fr);
        align-content: start;
        min-inline-size: 0;
        container: milo-inspector / inline-size;
        color: var(--sidebar-foreground);
        font-size: var(--milo-font-size);
        gap: var(--milo-inspector-section-gap);
        box-sizing: border-box;
        inline-size: 100%;
        padding: var(--milo-inspector-inset);
    }
    .standalone {
        block-size: 100dvh;
        overflow: hidden auto;
        scrollbar-width: var(--milo-scrollbar-width);
    }
    @container milo-inspector (max-width: 224px) {
        .details > :global(*) { min-inline-size: 0; overflow-wrap: anywhere; }
    }
</style>
