<script lang="ts">
    import type { Snippet } from "svelte";
    import { cn } from "../internal/utils.js";

    let { title, actions, class: className }: {
        title: Snippet;
        actions?: Snippet;
        class?: string;
    } = $props();
</script>

<header data-slot="modal-header" class={cn("flex h-11 shrink-0 items-center justify-between gap-3 border-b border-border/60 px-4", className)}>
    <div class="min-w-0 flex-1 truncate text-sm font-semibold">
        {@render title()}
    </div>
    {#if actions}
        <div class="flex shrink-0 items-center">
            {@render actions()}
        </div>
    {/if}
</header>
