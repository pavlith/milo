<script lang="ts">
    import type { Snippet } from "svelte";
    import { Toolbar } from "@milo-platform/ui/toolbar";

    let { label, children, search, count, class: classes }: {
        label: string;
        children: Snippet;
        search?: Snippet;
        count?: Snippet;
        class?: string;
    } = $props();
</script>

<Toolbar class={["view-options", classes]} aria-label={label} {search}>
    {@render children()}
    {@render count?.()}
</Toolbar>
