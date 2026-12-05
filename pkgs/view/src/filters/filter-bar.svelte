<script lang="ts">
    import type { Snippet } from "svelte";
    import ViewOptions from "../layout/view-options.svelte";
    let { label, children }: { label: string; children: Snippet } = $props();
</script>

<ViewOptions {label} {children} class="filter-bar" />
