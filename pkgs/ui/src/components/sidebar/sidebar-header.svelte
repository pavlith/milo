<script lang="ts">
    import type { Snippet } from "svelte";
    import Toolbar from "../../composites/toolbar/toolbar.svelte";

    let { heading, actions, nested, divider }: {
        heading: Snippet;
        actions: Snippet;
        nested?: boolean;
        divider?: "start" | "end";
    } = $props();
</script>

<Toolbar variant="chrome" data-sidebar-action-scope
    class={["h-editor-tab shrink-0 justify-between pe-1", nested ? "ps-1" : "ps-3",
        divider === "start" && "border-t", divider === "end" && "border-b"]}>
    {@render heading()}
    <div class="flex shrink-0 items-center">
        {@render actions()}
    </div>
</Toolbar>
