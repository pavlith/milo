<script lang="ts" generics="T">
    import type { Snippet } from "svelte";
    import { latestRequest } from "./pagination";
    import ListView from "./list-view.svelte";
    import ListItem from "./list-item.svelte";
    let { label, load, keyOf, select, result, failed, empty, minimum = 1, query = $bindable(""), showInput = true }: {
        label: string;
        load: (search: string) => Promise<readonly T[]>;
        keyOf: (item: T) => string | number;
        select: (item: T) => void;
        result: Snippet<[T]>;
        failed: string;
        empty: string;
        minimum?: number;
        query?: string;
        showInput?: boolean;
    } = $props();
    let items = $state.raw<readonly T[]>([]);
    let status = $state<"idle" | "loading" | "ready" | "failed">("idle");
    const requests = latestRequest();

    $effect(() => {
        const input = query.trim();
        const search = load;
        items = [];
        status = "idle";
        if (input.length < minimum) return;
        const current = requests.begin();
        status = "loading";
        const timer = setTimeout(async () => {
            try {
                const response = await search(input);
                if (current()) {
                    items = response;
                    status = "ready";
                }
            } catch {
                if (current()) status = "failed";
            }
        }, 180);
        return () => { clearTimeout(timer); requests.invalidate(); };
    });
</script>

{#if showInput}<input type="search" aria-label={label} placeholder={label} bind:value={query} aria-busy={status === "loading"} />{/if}
{#if status === "failed"}
    <p role="status">{failed}</p>
{:else if status === "ready" && !items.length}
    <p role="status">{empty}</p>
{:else if items.length}
    <ListView {items} {keyOf} aria-label={label}>
        {#snippet row(item)}
            <ListItem><button type="button" onclick={() => select(item)}>{@render result(item)}</button></ListItem>
        {/snippet}
    </ListView>
{/if}
