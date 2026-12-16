<script lang="ts" generics="T">
    import { Button } from "@milo-platform/ui/button";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { NoResultsState } from "@milo-platform/ui/empty-state";
    import { Input } from "@milo-platform/ui/input";
    import { SearchInput } from "@milo-platform/ui/search-input";
    import * as Popover from "@milo-platform/ui/popover";
    import XIcon from "@lucide/svelte/icons/x";
    import type { Snippet } from "svelte";
    import ListView from "../collections/list/list-view.svelte";
    import ListItem from "../collections/list/list-item.svelte";
    let { label, clearLabel, load, keyOf, select, result, failed, empty, loading, retry, minimum = 1,
        query = $bindable(""), showInput = true, trigger, selection }: {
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
        trigger?: { id?: string; text: string; disabled?: boolean; describedBy?: string; clear?: () => void; clearLabel?: string };
        selection?: {
            items: readonly T[];
            label: (item: T) => string;
            remove: (item: T) => void;
            removeLabel: (item: T) => string;
        };
    } = $props();
    let open = $state(false);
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
        if ((trigger && !open) || input.length < minimum) return;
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

    function choose(item: T) {
        select(item);
        if (trigger) {
            open = false;
            query = "";
        }
    }
</script>

{#snippet picker()}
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
    <NoResultsState message={empty} />
{:else if items.length}
    <ListView bind:ref={results} {items} {keyOf} aria-label={label}>
        {#snippet row(item)}
            <ListItem><Button variant="ghost" data-picker-result onkeydown={navigate} onclick={() => choose(item)}>{@render result(item)}</Button></ListItem>
        {/snippet}
    </ListView>
{/if}
{/snippet}

{#if trigger}
    <div class="picker-control">
        <Popover.Root bind:open>
            <Popover.Trigger>
                {#snippet child({ props })}
                    <Button {...props} id={trigger?.id} disabled={trigger?.disabled} aria-describedby={trigger?.describedBy} variant="outline">
                        <span class="trigger-label" title={trigger?.text}>{trigger?.text}</span>
                    </Button>
                {/snippet}
            </Popover.Trigger>
            <Popover.Content align="start" aria-label={label} class="entity-picker">
                {@render picker()}
            </Popover.Content>
        </Popover.Root>
        {#if trigger.clear && trigger.clearLabel}
            <Button variant="ghost" size="icon" disabled={trigger.disabled} aria-label={trigger.clearLabel} title={trigger.clearLabel} onclick={trigger.clear}>
                <XIcon aria-hidden="true" />
            </Button>
        {/if}
    </div>
{:else}
    {@render picker()}
{/if}

{#if selection?.items.length}
    <ul class="selected-values" aria-label={label}>
        {#each selection.items as item (keyOf(item))}
            <li>
                <Button variant="outline" size="sm" aria-label={selection.removeLabel(item)} onclick={() => selection?.remove(item)}>
                    {selection.label(item)}<XIcon aria-hidden="true" />
                </Button>
            </li>
        {/each}
    </ul>
{/if}

{#snippet retrySearch()}<Button variant="outline" onclick={() => revision++}>{retry}</Button>{/snippet}

<style>
    .picker-control, .selected-values { display: flex; align-items: center; gap: var(--milo-space-2); min-inline-size: 0; }
    .picker-control > :global(button:first-child) { flex: 1 1 auto; min-inline-size: 0; justify-content: start; }
    .trigger-label { min-inline-size: 0; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
    .selected-values { flex-wrap: wrap; margin: 0; padding: 0; list-style: none; }
    :global(.entity-picker) { max-inline-size: calc(100vw - var(--milo-space-8)); }
</style>
