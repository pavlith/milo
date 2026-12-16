<script lang="ts" generics="T">
    import { tick, untrack, type Snippet } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState, Skeleton } from "@milo-platform/ui/loading-state";

    let { resource, load, onDataChanged, onRefresh, loading, empty, failed, retry, children }: {
        resource?: string;
        load: (resource: string, signal: AbortSignal) => Promise<T | null | undefined>;
        onDataChanged?: (refresh: () => void) => () => void;
        onRefresh?: (refresh: () => void | Promise<void>) => () => void;
        loading: string;
        empty: string;
        failed: string;
        retry: string;
        children: Snippet<[T]>;
    } = $props();
    let value = $state.raw<T | null>();
    let error = $state(false);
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
        value = id ? undefined : null;
        if (!id) return;
        const request = new AbortController();
        const read = untrack(() => load);
        pending = read(id, request.signal).then(result => {
            if (!request.signal.aborted) value = result ?? null;
        }).catch(() => {
            if (!request.signal.aborted) error = true;
        });
        return () => request.abort();
    });
</script>

<div class="details">
    {#if error}
        <ErrorState message={failed}>
            {#snippet retry()}<Button variant="outline" size="sm" onclick={() => { version++; }}>{retry}</Button>{/snippet}
        </ErrorState>
    {:else if value === undefined && resource}
        <LoadingState message={loading} />
        <Skeleton rows={2} />
    {:else if value == null}
        <EmptyState message={empty} />
    {:else}
        {@render children(value)}
    {/if}
</div>

<style>
    .details {
        display: grid;
        align-content: start;
        gap: var(--milo-space-4);
        box-sizing: border-box;
        block-size: 100dvh;
        overflow: hidden auto;
        padding: var(--milo-space-4);
        scrollbar-width: var(--milo-scrollbar-width);
    }
</style>
