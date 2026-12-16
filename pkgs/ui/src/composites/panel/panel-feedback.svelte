<script lang="ts">
    import EmptyState from "../../feedback/empty-state/empty-state.svelte";
    import ErrorState from "../../feedback/error-state/error-state.svelte";
    import LoadingState from "../../feedback/loading-state/loading-state.svelte";

    let { kind, message, inset = false, class: className }: {
        kind: "loading" | "error" | "empty";
        message: string;
        inset?: boolean;
        class?: string;
    } = $props();
</script>

<div class={["panel-feedback", inset && "inset", className]}>
    {#if kind === "loading"}
        <LoadingState {message} />
    {:else if kind === "error"}
        <ErrorState {message} />
    {:else}
        <EmptyState {message} role="status" />
    {/if}
</div>

<style>
    .panel-feedback { min-inline-size: 0; overflow-wrap: anywhere; color: var(--muted-foreground); font-size: var(--milo-text-caption); }
    .inset { padding: var(--milo-space-4) var(--milo-space-6); }
</style>
