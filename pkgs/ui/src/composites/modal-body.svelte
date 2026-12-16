<script lang="ts">
    import type { Snippet } from "svelte";
    import { cn } from "../internal/utils.js";

    let { children, class: className }: { children: Snippet; class?: string } = $props();
</script>

<div data-slot="modal-body" class={cn("min-h-0 min-w-0 flex-1 overflow-y-auto overscroll-contain scrollbar-thin [scrollbar-gutter:stable] px-4 py-4", className)}>
    <div data-slot="modal-body-content" class="min-w-0">
        {@render children()}
    </div>
</div>
