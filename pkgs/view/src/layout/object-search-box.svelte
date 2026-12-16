<script lang="ts" generics="T">
    import { Button } from "@milo-platform/ui/button";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { Input } from "@milo-platform/ui/input";
    import { SearchInput } from "@milo-platform/ui/search-input";
    import type { Snippet } from "svelte";
    import ListView from "../collections/list/list-view.svelte";
    import ListItem from "../collections/list/list-item.svelte";
    let { label, clearLabel, load, keyOf, select, result, failed, empty, loading, retry, minimum = 1, query = $bindable(""), showInput = true }: {
        label: string;
        clearLabel?: string;
        load: (search: string, signal: AbortSignal) => Promise<readonly T[]>;
        keyOf: (item: T) => string | number;
        select: (item: T) => void;
        result: Snippet<[T]>;
        failed: string;
        empty: string;
        loading?: string;
        retry?: string;
        minimum?: number;
        query?: string;
        showInput?: boolean;
    } = $props();
    let items = $state.raw<readonly T[]>([]);
    let status = $state<"idle" | "loading" | "ready" | "failed">("idle");

    let input: HTMLInputElement | null = $state(null);
    let results: HTMLUListElement | null = $state(null);

    function navigate(event: KeyboardEvent) {
        const { key, currentTarget } = event;
        if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
        if (key === "Escape" && input && currentTarget !== input) {
            event.preventDefault();
            event.stopPropagation();
            input.focus();
            return;
        }
        if (key !== "ArrowDown" && key !== "ArrowUp") return;
        const buttons = Array.from(results?.querySelectorAll<HTMLButtonElement>("[data-picker-result]") ?? []);
        const index = buttons.findIndex((button) => button === currentTarget);
        const next = index < 0
            ? buttons[key === "ArrowDown" ? 0 : buttons.length - 1]
            : buttons[index + (key === "ArrowDown" ? 1 : -1)] ?? input;
        if (next) {
            event.preventDefault();
            next.focus();
        }
    }

    let revision = $state(0);
    $effect(() => {
        revision;
        const input = query.trim();
        const search = load;
        items = [];
        status = "idle";
        if (input.length < minimum) return;
        const request = new AbortController();
        status = "loading";
        const timer = setTimeout(async () => {
            try {
                const response = await search(input, request.signal);
                if (!request.signal.aborted) {
                    items = response;
                    status = "ready";
                }
            } catch {
                if (!request.signal.aborted) status = "failed";
            }
        }, 180);
        return () => { clearTimeout(timer); request.abort(); };
    });
</script>

{#if showInput}
    {#if clearLabel}
        <SearchInput bind:ref={input} onkeydown={navigate} {label} {clearLabel} value={query} change={(value) => { query = value; }} aria-busy={status === "loading"} />
    {:else}
        <Input bind:ref={input} onkeydown={navigate} type="search" aria-label={label} placeholder={label} bind:value={query} aria-busy={status === "loading"} />
    {/if}
{/if}
{#if status === "failed"}
    <ErrorState message={failed} retry={retry ? retrySearch : undefined} />
{:else if status === "loading" && loading}
    <LoadingState message={loading} />
{:else if status === "ready" && !items.length && empty}
    <EmptyState role="status" message={empty} />
{:else if items.length}
    <ListView bind:ref={results} {items} {keyOf} aria-label={label}>
        {#snippet row(item)}
            <ListItem><button type="button" class="ui-focus" data-picker-result onkeydown={navigate} onclick={() => select(item)}>{@render result(item)}</button></ListItem>
        {/snippet}
    </ListView>
{/if}

{#snippet retrySearch()}<Button variant="outline" onclick={() => revision++}>{retry}</Button>{/snippet}
