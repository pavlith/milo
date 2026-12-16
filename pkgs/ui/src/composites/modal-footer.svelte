<script lang="ts">
    import type { Snippet } from "svelte";
    import { cn } from "../internal/utils.js";

    let { children, class: className }: { children: Snippet; class?: string } = $props();
</script>

<footer data-slot="modal-footer" class={cn("flex min-h-14 shrink-0 flex-wrap items-center justify-end gap-2 border-t border-border/60 bg-muted/30 px-4 py-2.5", className)}>
    {@render children()}
</footer>
