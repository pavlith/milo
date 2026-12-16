<script lang="ts">
    import type { Snippet } from "svelte";
    import { EmptyState, NoResultsState } from "@milo-platform/ui/empty-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { pagePhase, type PageProgress } from "./page-phase";

    let { page, loading, failed, empty, retry, retryMore, searching, noResults, refreshing, loadingMore,
        refreshFailed, moreFailed, skeleton, emptyAction, class: className }: {
        page: PageProgress;
        loading: string;
        failed: string;
        empty: string;
        retry: Snippet;
        retryMore?: Snippet;
        searching?: boolean;
        noResults?: string;
        refreshing?: string;
        loadingMore?: string;
        refreshFailed?: string;
        moreFailed?: string;
        skeleton?: Snippet;
        emptyAction?: Snippet;
        class?: string;
    } = $props();

    let phase = $derived(pagePhase(page, searching));
</script>

{#if phase === "initial-failed" || phase === "refresh-failed" || phase === "more-failed"}
    <ErrorState class={className}
        message={(phase === "refresh-failed" ? refreshFailed : phase === "more-failed" ? moreFailed : undefined) ?? failed}
        retry={phase === "more-failed" ? retryMore ?? retry : retry} />
{:else if phase === "initial" || phase === "refreshing" || phase === "more"}
    <LoadingState class={className}
        message={(phase === "refreshing" ? refreshing : phase === "more" ? loadingMore : undefined) ?? loading} />
    {#if phase === "initial"}{@render skeleton?.()}{/if}
{:else if phase === "no-results"}
    <NoResultsState class={className} message={noResults ?? empty} action={emptyAction} />
{:else if phase === "empty"}
    <EmptyState class={className} message={empty} action={emptyAction} />
{/if}
