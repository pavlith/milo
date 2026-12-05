<script lang="ts">
    import type { Snippet } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import ViewOptions from "../layout/view-options.svelte";

    let { label, children, search, count, reset }: {
        label: string;
        children: Snippet;
        search?: Snippet;
        count?: Snippet;
        reset?: { label: string; disabled?: boolean; run: () => void };
    } = $props();
</script>

<ViewOptions {label} {search} {count} class="filter-bar">
    {@render children()}
    {#if reset}<Button variant="ghost" disabled={reset.disabled} onclick={reset.run}>{reset.label}</Button>{/if}
</ViewOptions>
