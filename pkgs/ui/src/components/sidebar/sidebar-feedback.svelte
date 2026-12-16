<script lang="ts">
    import { Button } from "../button/index.ts";
    import EmptyState from "../../feedback/empty-state/empty-state.svelte";
    import ErrorState from "../../feedback/error-state/error-state.svelte";
    import LoadingState from "../../feedback/loading-state/loading-state.svelte";

    let { state, message, description, retry, retryLabel, disabled = false, more }: {
        state: "loading" | "empty" | "error" | "more";
        message: string;
        description?: string;
        retry?: () => unknown;
        retryLabel?: string;
        disabled?: boolean;
        more?: () => unknown;
    } = $props();
</script>

{#snippet retryAction()}
    <Button size="xs" variant="outline" onclick={() => { retry?.(); }} {disabled}>{retryLabel ?? message}</Button>
{/snippet}

{#if state === "loading"}
    <LoadingState class="sidebar-feedback" {message} {description} />
{:else if state === "empty"}
    <EmptyState class="sidebar-feedback" {message} {description} />
{:else if state === "error"}
    <ErrorState class="sidebar-feedback" {message} {description} retry={retry ? retryAction : undefined} />
{:else}
    <div class="sidebar-feedback">
        <Button size="xs" variant="ghost" {disabled} onclick={() => { more?.(); }}>{message}</Button>
    </div>
{/if}
