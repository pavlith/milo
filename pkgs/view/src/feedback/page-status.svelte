<script lang="ts">
    import type { Snippet } from "svelte";
    import { EmptyState } from "@milo-platform/ui/empty-state";

    let { page, loading, failed, empty, retry, class: className }: {
        page: { loaded: boolean; failed: boolean; items: readonly unknown[] };
        loading: string;
        failed: string;
        empty: string;
        retry: Snippet;
        class?: string;
    } = $props();
</script>

{#if page.failed}
    <EmptyState class={className} role="alert" message={failed} />
    {@render retry()}
{:else if !page.loaded}
    <EmptyState class={className} role="status" message={loading} />
{:else if !page.items.length}
    <EmptyState class={className} message={empty} />
{/if}
