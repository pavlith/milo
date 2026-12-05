<script lang="ts">
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import CircleAlert from "@lucide/svelte/icons/circle-alert";
    import LoaderCircle from "@lucide/svelte/icons/loader-circle";
    import Search from "@lucide/svelte/icons/search";

    let { state, message }: { state: "loading" | "empty" | "error"; message: string } = $props();
    let Icon = $derived(state === "loading" ? LoaderCircle : state === "error" ? CircleAlert : Search);
</script>

{#snippet stateIcon()}<Icon class="mt-0.5 size-4 shrink-0" aria-hidden="true" />{/snippet}

{#if state === "loading"}
    <LoadingState class="mobile-panel mobile-state" {message} icon={stateIcon} />
{:else if state === "error"}
    <ErrorState class="mobile-panel mobile-state" {message} icon={stateIcon} />
{:else}
    <EmptyState class="mobile-panel mobile-state" {message} icon={stateIcon} role="status" />
{/if}
