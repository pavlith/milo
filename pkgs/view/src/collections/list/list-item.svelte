<script lang="ts">
    import type { Snippet } from "svelte";
    import type { HTMLLiAttributes } from "svelte/elements";

    let { children, ...attributes }: HTMLLiAttributes & { children: Snippet } = $props();
</script>

<li {...attributes}>
    {@render children()}
</li>
